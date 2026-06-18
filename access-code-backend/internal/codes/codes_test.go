package codes

import (
	"strings"
	"testing"
)

func TestGenerateFormat(t *testing.T) {
	display, normalized, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(display, "RUVA-") {
		t.Fatalf("missing prefix: %s", display)
	}
	parts := strings.Split(display, "-")
	if len(parts) != 4 {
		t.Fatalf("expected 4 groups, got %d (%s)", len(parts), display)
	}
	for _, g := range parts[1:] {
		if len(g) != 5 {
			t.Fatalf("group not 5 chars: %s", g)
		}
		for _, r := range g {
			if !strings.ContainsRune(Alphabet, r) {
				t.Fatalf("char %q not in alphabet", r)
			}
		}
	}
	// Normalized strips dashes and keeps RUVA + 15 random chars = 19.
	if len(normalized) != 19 {
		t.Fatalf("normalized length = %d, want 19 (%s)", len(normalized), normalized)
	}
}

func TestGenerateUniqueness(t *testing.T) {
	const n = 5000
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		_, norm, err := New()
		if err != nil {
			t.Fatal(err)
		}
		if seen[norm] {
			t.Fatalf("duplicate code generated: %s", norm)
		}
		seen[norm] = true
	}
}

func TestNormalizeCanonical(t *testing.T) {
	got := Normalize("ruva abcde-fghjk_mnpqr")
	want := "RUVAABCDEFGHJKMNPQR"
	if got != want {
		t.Fatalf("Normalize = %q, want %q", got, want)
	}
}

func TestMaskedHidesSecret(t *testing.T) {
	display, _, _ := New()
	masked := MaskedOf(display)
	if !strings.Contains(masked, "*") {
		t.Fatalf("masked code reveals everything: %s", masked)
	}
	if masked == display {
		t.Fatal("masked equals plaintext")
	}
	// Only the first group should survive.
	if strings.Count(masked, "*") < 5 {
		t.Fatalf("not enough masking: %s", masked)
	}
}

func TestSealRoundTrip(t *testing.T) {
	key := DeriveKey("unit-test-secret")
	pt := []byte("RUVA-ABCDE-FGHJK-MNPQR")
	sealed, err := Seal(key, pt)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "RUVA") {
		t.Fatal("sealed blob leaks plaintext")
	}
	out, err := Open(key, sealed)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(pt) {
		t.Fatalf("roundtrip mismatch: %s", out)
	}
}

func TestHMACDeterministic(t *testing.T) {
	a := HMAC([]byte("pep"), []byte("ABC"))
	b := HMAC([]byte("pep"), []byte("ABC"))
	if len(a) != 32 {
		t.Fatalf("HMAC-SHA256 should be 32 bytes, got %d", len(a))
	}
	if string(a) != string(b) {
		t.Fatal("HMAC not deterministic")
	}
}
