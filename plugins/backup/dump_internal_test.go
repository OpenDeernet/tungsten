package backup

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// A backup the disk refuses leaves no goroutine behind: one a day would
// pile up for as long as the disk is full or misconfigured.
func TestARefusedBackupLeavesNothingRunning(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{}, laraveltest.FakeDisk("local"))
	from := filepath.Join(t.TempDir(), "dump")
	if err := os.WriteFile(from, make([]byte, 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	// A file where the directory should be: the disk cannot write below it.
	if err := storage.Use("local").Put(client.Context(), "backups", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := gzipOnto(client.Context(), "local", from, "backups/a.gz"); err == nil {
		t.Fatal("the disk took the backup")
	}
	running := func() bool {
		buf := make([]byte, 1<<20)
		return strings.Contains(string(buf[:runtime.Stack(buf, true)]), "gzipOnto.func")
	}
	for deadline := time.Now().Add(5 * time.Second); running(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the goroutine that packs the backup still runs")
		}
	}
}

// Neither database's password is on the command line, where every user of
// the server could read it.
func TestPasswordsStayOffTheCommandLine(t *testing.T) {
	for raw, want := range map[string]string{
		"postgres://app:s3cr%40t@db:5432/shop?sslmode=require":     "postgres://app@db:5432/shop?sslmode=require",
		"postgres://app@db/shop?password=s3cr%40t&sslmode=disable": "postgres://app@db/shop?sslmode=disable",
	} {
		got, env, err := postgresURL(raw)
		if err != nil || got != want || !slices.Equal(env, []string{"PGPASSWORD=s3cr@t"}) {
			t.Errorf("postgresURL(%q) = %q, %v, %v", raw, got, env, err)
		}
	}
	if got, env, err := postgresURL("postgres://postgres@127.0.0.1/laravel"); err != nil || got != "postgres://postgres@127.0.0.1/laravel" || env != nil {
		t.Errorf("without a password: %q, %v, %v", got, env, err)
	}
	if _, _, err := postgresURL("postgres://app:s3cret@db:port/shop"); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("a broken address: %v", err)
	}

	args, env, err := mysqlArgs("mysql://root:s3cr%40t@db:3307/shop")
	if err != nil || !slices.Equal(args, []string{"--host=db", "--port=3307", "--user=root", "shop"}) || !slices.Equal(env, []string{"MYSQL_PWD=s3cr@t"}) {
		t.Errorf("mysqlArgs = %q, %q, %v", args, env, err)
	}
	if _, _, err := mysqlArgs("nonsense"); err == nil {
		t.Error("an address without a host was taken")
	}
}

func TestAMissingToolIsNamed(t *testing.T) {
	if err := run(t.Context(), nil, "no-such-dump-tool"); err == nil || !strings.Contains(err.Error(), "no-such-dump-tool is not on this server's PATH") {
		t.Errorf("run = %v", err)
	}
}

func TestOptions(t *testing.T) {
	asked := false
	p := New().Disk("s3").At("03:30").Can(func(*web.Request) error { asked = true; return nil })
	if p.disk != "s3" || p.at != "03:30" || p.can(nil) != nil || !asked {
		t.Errorf("the options were not kept: %+v", p)
	}
}

func TestSizesAndAges(t *testing.T) {
	for n, want := range map[int64]string{512: "512 B", 72 << 10: "72 KB", 5 << 20: "5.0 MB", 3 << 30: "3.0 GB"} {
		if got := size(n); got != want {
			t.Errorf("size(%d) = %q, want %q", n, got, want)
		}
	}
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{time.Second: "just now", 5 * time.Minute: "5 min ago", 30 * time.Hour: "30 h ago", 72 * time.Hour: "3 d ago"} {
		if got := ago(now, now.Add(-d)); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}
