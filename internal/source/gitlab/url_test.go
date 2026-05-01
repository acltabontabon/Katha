package gitlab

import "testing"

func TestDisplayHost(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw  string
		want string
	}{
		{raw: "", want: "gitlab.com"},
		{raw: "   ", want: "gitlab.com"},
		{raw: "https://gitlab.com/", want: "gitlab.com"},
		{raw: "http://gitlab.example.com:8080/", want: "gitlab.example.com:8080"},
		{raw: "gitlab.acme.corp", want: "gitlab.acme.corp"},
	}
	for _, tt := range tests {
		if got := DisplayHost(tt.raw); got != tt.want {
			t.Fatalf("DisplayHost(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
