package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSignInSaysWhetherClaudeIsInvited(t *testing.T) {
	for _, invited := range []bool{true, false} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body := fmt.Sprintf(`{"token":"t","user":"u","device":"iphone","expiresAt":"2027-11-29T00:00:00Z","claude":%t}`, invited)
			_, _ = w.Write([]byte(body)) //nolint:errcheck // test server
		}))
		got, err := SignInWithApple(srv.URL, "apple-token", "iphone")
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf(`"claude":%t`, invited); !strings.Contains(got, want) {
			t.Errorf("session %s; want %s", got, want)
		}
	}
}

func TestDeleteAccountCallsTheServer(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.URL.Path + " " + r.Header.Get("Authorization")
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":"invalid or expired token; sign in again"}`)) //nolint:errcheck // test server
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()

	if err := DeleteAccount(srv.URL, "good"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if got != "DELETE /api/account Bearer good" {
		t.Fatalf("server saw %q", got)
	}
	if err := DeleteAccount(srv.URL, "stale"); err == nil || !strings.Contains(err.Error(), "sign in again") {
		t.Fatalf("a refused token should come back as an error, got %v", err)
	}
}
