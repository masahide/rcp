package bytesize

import (
	"errors"
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	for input, want := range map[string]uint64{
		"0": 0, "42B": 42, " 1.5MB ": 1572864, ".5K": 512, "1.": 1,
		"2.9": 2, "1P": 1 << 50, "18446744073709551615": math.MaxUint64,
	} {
		got, err := Parse(input)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v, want %d", input, got, err, want)
		}
	}
	for _, input := range []string{"", "-1K", "x1", "1.2.3", "1 MiB", "1MBjunk", "18446744073709551616", "16384P"} {
		if _, err := Parse(input); !errors.Is(err, ErrParse) {
			t.Errorf("Parse(%q) = %v, want ErrParse", input, err)
		}
	}
}
