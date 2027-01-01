package bytesize

import (
	"errors"
	"math/big"
	"regexp"
	"strings"
)

var sizePattern = regexp.MustCompile(`^([0-9]+(?:\.[0-9]*)?|\.[0-9]+)([kKmMgGtTpP]?)[bB]?$`)

// ErrParse indicates a malformed size or a value outside the uint64 range.
var ErrParse = errors.New("parse error")

// Parse converts a byte count with an optional binary K, M, G, T, or P suffix.
// Any fraction of a byte is discarded.
func Parse(s string) (uint64, error) {
	parts := sizePattern.FindStringSubmatch(strings.TrimSpace(s))
	if parts == nil {
		return 0, ErrParse
	}
	value, ok := new(big.Rat).SetString(parts[1])
	if !ok {
		return 0, ErrParse
	}
	if parts[2] != "" {
		power := strings.Index("kmgtp", strings.ToLower(parts[2])) + 1
		scale := new(big.Int).Lsh(big.NewInt(1), uint(10*power))
		value.Mul(value, new(big.Rat).SetInt(scale))
	}
	whole := new(big.Int).Quo(value.Num(), value.Denom())
	if !whole.IsUint64() {
		return 0, ErrParse
	}
	return whole.Uint64(), nil
}

// MustParse converts s to bytes and returns zero if parsing fails.
func MustParse(s string) uint64 {
	n, _ := Parse(s)
	return n
}
