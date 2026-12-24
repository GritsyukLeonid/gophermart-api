package luhn

import (
	"strings"
	"testing"
)

func TestValid(t *testing.T) {
	for n, want := range map[string]bool{"": false, "9x": false, "18": true, "19": false, "12345678903": true, "2377225624": true, strings.Repeat("0", 40) + "18": true} {
		if Valid(n) != want {
			t.Errorf("%q want %t", n, want)
		}
	}
}
