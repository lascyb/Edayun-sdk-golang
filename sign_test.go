package edayun

import "testing"

func TestSign(t *testing.T) {
	got, err := Sign([]byte(`{"a":1}`), "secret")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := Sign([]byte(`{"a":1}`), "secret")
	if got != want || len(got) != 32 {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeToken(t *testing.T) {
	if normalizeToken("abc") != "Bearer abc" {
		t.Fatal(normalizeToken("abc"))
	}
	if normalizeToken("Bearer abc") != "Bearer abc" {
		t.Fatal(normalizeToken("Bearer abc"))
	}
}
