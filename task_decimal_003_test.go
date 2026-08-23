package decimal

import "testing"

func TestTaskDecimal003BankersRoundingTie(t *testing.T) {
	got := RequireFromString("2.5").StringFixedBank(0)
	if want := "2"; got != want {
		t.Fatalf("StringFixedBank(2.5, 0) = %s, want %s", got, want)
	}

	got = RequireFromString("3.5").StringFixedBank(0)
	if want := "4"; got != want {
		t.Fatalf("StringFixedBank(3.5, 0) = %s, want %s", got, want)
	}
}
