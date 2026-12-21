package db_test

import (
	"errors"
	"math"
	"testing"

	"github.com/bit-issues/backend/internal/db"
)

func TestCountToInt(t *testing.T) {
	t.Parallel()

	is32Bit := int64(math.MaxInt) < math.MaxInt64

	tests := []struct {
		name         string
		total        int64
		want         int
		wantOverflow bool
	}{
		{name: "zero", total: 0, want: 0},
		{name: "small", total: 42, want: 42},
		{name: "max int32", total: math.MaxInt32, want: math.MaxInt32},
		{name: "above max int32", total: math.MaxInt32 + 1, wantOverflow: is32Bit},
		{name: "max int64", total: math.MaxInt64, wantOverflow: is32Bit},
		{name: "negative", total: -1, wantOverflow: true},
	}

	// On 64-bit, values above MaxInt32 fit in int; want is derived below.
	for i := range tests {
		if !tests[i].wantOverflow && tests[i].want == 0 && tests[i].total > 0 {
			tests[i].want = int(tests[i].total)
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := db.CountToInt(tt.total)
			if tt.wantOverflow {
				if !errors.Is(err, db.ErrCountOverflow) {
					t.Fatalf("CountToInt(%d) error = %v, want ErrCountOverflow", tt.total, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("CountToInt(%d) unexpected error: %v", tt.total, err)
			}
			if got != tt.want {
				t.Fatalf("CountToInt(%d) = %d, want %d", tt.total, got, tt.want)
			}
		})
	}
}
