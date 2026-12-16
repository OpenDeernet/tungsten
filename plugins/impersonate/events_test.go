package impersonate_test

import (
	"context"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	"github.com/tungstengo/tungsten/plugins/impersonate"
)

// A listener for auth.LoggedIn can tell a person signing in from an
// impersonation starting or ending, which dispatch the same event.
func TestListenersCanTellASwitchFromASignIn(t *testing.T) {
	var got []string
	note := func(ctx context.Context, name string) {
		if impersonate.Switching(ctx) {
			name += " (switch)"
		}
		got = append(got, name)
	}
	client, ids := newAppWith(t, []laravel.Listener{
		laravel.Listen(func(ctx context.Context, e auth.LoggedIn[User]) error {
			note(ctx, e.User.Name)
			return nil
		}),
	})

	signIn(t, client, "ada@example.com")
	client.PostJSON("/admin/api/r/users/actions/impersonate", map[string]any{"ids": []any{ids["cem@example.com"]}}).AssertOK()
	client.WithHeader("Accept", "application/json").Post(impersonate.StopPath, nil).AssertOK()
	client.PostJSON("/admin/api/logout", nil).AssertOK()
	signIn(t, client, "ada@example.com")

	want := []string{"Ada Admin", "Cem Customer (switch)", "Ada Admin (switch)", "Ada Admin"}
	if !slices.Equal(got, want) {
		t.Fatalf("auth.LoggedIn: got %q, want %q", got, want)
	}
}
