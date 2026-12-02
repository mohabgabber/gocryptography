package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStandardCiphers(t *testing.T) {
	for _, tc := range []struct {
		req  request
		want string
	}{
		{request{Method: "caesar", Operation: "encode", Text: "Xyz, Café!", Shift: 3}, "Abc, Fdié!"},
		{request{Method: "caesar", Operation: "decode", Text: "Abc", Shift: 3}, "Xyz"},
		{request{Method: "vigenere", Operation: "encode", Text: "ATTACK AT DAWN!", Key: "LEMON"}, "LXFOPV EF RNHR!"},
		{request{Method: "vigenere", Operation: "decode", Text: "LXFOPV EF RNHR!", Key: "LEMON"}, "ATTACK AT DAWN!"},
	} {
		got, err := transform(tc.req, true)
		if err != nil || got.Text != tc.want {
			t.Fatalf("%+v: got %q (%v), want %q", tc.req, got.Text, err, tc.want)
		}
	}
}

func TestLegacyRoundTrip(t *testing.T) {
	text := "A string: !\"' with spaces"
	if got := legacyCaesar(legacyCaesar(text, false), true); got != text {
		t.Fatalf("legacy round trip got %q", got)
	}
}

func TestCLIAndWeb(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"caesar", "encode"}, strings.NewReader("xyz"), &out, &errOut)
	if code != 0 || strings.TrimSpace(out.String()) != "abc" {
		t.Fatalf("CLI got %d %q %q", code, out.String(), errOut.String())
	}
	r := httptest.NewRequest(http.MethodPost, "/api/transform",
		strings.NewReader(`{"method":"vigenere","operation":"encode","text":"Hello"}`))
	w := httptest.NewRecorder()
	site().ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid key: status %d", w.Code)
	}
}
