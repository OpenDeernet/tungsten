package admin

import "testing"

func TestCSVSafeKeepsNumbers(t *testing.T) {
	for in, want := range map[string]string{
		"-5": "-5", "+3.2": "+3.2", "12": "12",
		"-x": "'-x", "  =1+1": "'  =1+1", "@a": "'@a", "a=b": "a=b",
		"\n=1+1": "'\n=1+1", "\r\n=1": "'\r\n=1", "\v=1": "'\v=1", "\u00a0=1": "'\u00a0=1", "\ufeff=1": "'\ufeff=1", "\u200b=1": "'\u200b=1",
		"\uff1d1+1": "'\uff1d1+1", "\nHello": "\nHello", "": "", " ": " ",
	} {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}
