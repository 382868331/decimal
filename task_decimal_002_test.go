package decimal

import "testing"

func TestTaskDecimal002MixedScaleAddition(t *testing.T) {
	got := RequireFromString("1.25").Add(RequireFromString("0.5"))
	if want := RequireFromString("1.75"); !got.Equal(want) {
		t.Fatalf("1.25 + 0.5 = %s, want %s", got, want)
	}

	got = RequireFromString("-20.005").Add(RequireFromString("0.005"))
	if want := RequireFromString("-20"); !got.Equal(want) {
		t.Fatalf("-20.005 + 0.005 = %s, want %s", got, want)
	}
}
