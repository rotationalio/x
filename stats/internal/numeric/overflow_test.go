package numeric_test

import (
	"math"
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/stats/internal/numeric"
)

// Finite additions saturate only when IEEE-754 overflow is signaled.
func TestAddOverflow(t *testing.T) {
	previousMax := math.Nextafter(math.MaxFloat64, 0)
	// IEEE 754-2019, clause 7.4, tests overflow using the result rounded as if
	// the exponent range were unbounded. MaxFloat64+1 rounds back to MaxFloat64,
	// so it does not overflow; a zero addend likewise leaves it unchanged.
	cases := []struct {
		name             string
		left             float64
		right            float64
		want             float64
		wantIEEEOverflow bool
	}{
		{
			name:  "finite operands",
			left:  1.25,
			right: 2.5,
			want:  3.75,
		},
		{
			name:             "maximum on left plus one rounds to maximum",
			left:             math.MaxFloat64,
			right:            1,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "maximum on right plus one rounds to maximum",
			left:             1,
			right:            math.MaxFloat64,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "maximum plus smallest subnormal rounds to maximum",
			left:             math.MaxFloat64,
			right:            math.SmallestNonzeroFloat64,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "maximum plus zero",
			left:             math.MaxFloat64,
			right:            0,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "zero plus maximum",
			left:             0,
			right:            math.MaxFloat64,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "half maximum boundary",
			left:             math.MaxFloat64 / 2,
			right:            math.MaxFloat64 / 2,
			want:             math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "positive overflow adjacent maxima",
			left:             math.MaxFloat64,
			right:            previousMax,
			want:             math.MaxFloat64,
			wantIEEEOverflow: true,
		},
		{
			name:             "positive overflow maxima",
			left:             math.MaxFloat64,
			right:            math.MaxFloat64,
			want:             math.MaxFloat64,
			wantIEEEOverflow: true,
		},
		{
			name:             "negative maximum plus negative one rounds to negative maximum",
			left:             -math.MaxFloat64,
			right:            -1,
			want:             -math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:             "negative overflow adjacent maxima",
			left:             -math.MaxFloat64,
			right:            -previousMax,
			want:             -math.MaxFloat64,
			wantIEEEOverflow: true,
		},
		{
			name:             "negative overflow maxima",
			left:             -math.MaxFloat64,
			right:            -math.MaxFloat64,
			want:             -math.MaxFloat64,
			wantIEEEOverflow: true,
		},
		{
			name:             "negative half maximum boundary",
			left:             -math.MaxFloat64 / 2,
			right:            -math.MaxFloat64 / 2,
			want:             -math.MaxFloat64,
			wantIEEEOverflow: false,
		},
		{
			name:  "opposite maxima cancel",
			left:  math.MaxFloat64,
			right: -math.MaxFloat64,
			want:  0,
		},
		{
			name:  "maximum minus adjacent maximum",
			left:  math.MaxFloat64,
			right: -previousMax,
			want:  math.MaxFloat64 - previousMax,
		},
		{
			name:  "negative maximum plus maximum cancels",
			left:  -math.MaxFloat64,
			right: math.MaxFloat64,
			want:  0,
		},
		{
			name:  "explicit positive infinity",
			left:  math.Inf(1),
			right: 1,
			want:  math.Inf(1),
		},
		{
			name:  "explicit negative infinity",
			left:  math.Inf(-1),
			right: 1,
			want:  math.Inf(-1),
		},
		{
			name:  "opposite infinities produce NaN",
			left:  math.Inf(1),
			right: math.Inf(-1),
			want:  math.NaN(),
		},
		{
			name:  "NaN input",
			left:  math.NaN(),
			right: 1,
			want:  math.NaN(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, overflow := numeric.AddOverflow(tc.left, tc.right)
			assert.Equal(t, tc.wantIEEEOverflow, overflow)
			if math.IsNaN(tc.want) {
				assert.True(t, math.IsNaN(got))
				return
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// Finite products saturate only when IEEE-754 overflow is signaled.
func TestMultiplyOverflow(t *testing.T) {
	previousOne := math.Nextafter(1, 0)
	nextOne := math.Nextafter(1, 2)
	previousMax := math.Nextafter(math.MaxFloat64, 0)
	cases := []struct {
		name         string
		left         float64
		right        float64
		want         float64
		wantOverflow bool
	}{
		{
			name:  "finite operands",
			left:  1.5,
			right: 2,
			want:  3,
		},
		{
			name:  "maximum times one",
			left:  math.MaxFloat64,
			right: 1,
			want:  math.MaxFloat64,
		},
		{
			name:  "maximum on right times one",
			left:  1,
			right: math.MaxFloat64,
			want:  math.MaxFloat64,
		},
		{
			name:  "maximum times value below one rounds to previous maximum",
			left:  math.MaxFloat64,
			right: previousOne,
			want:  previousMax,
		},
		{
			name:         "maximum times value above one overflows",
			left:         math.MaxFloat64,
			right:        nextOne,
			want:         math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:         "value above one times maximum overflows",
			left:         nextOne,
			right:        math.MaxFloat64,
			want:         math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:  "maximum times one half",
			left:  math.MaxFloat64,
			right: 0.5,
			want:  math.MaxFloat64 / 2,
		},
		{
			name:  "one half times maximum",
			left:  0.5,
			right: math.MaxFloat64,
			want:  math.MaxFloat64 / 2,
		},
		{
			name:         "maximum times two overflows",
			left:         math.MaxFloat64,
			right:        2,
			want:         math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:         "two times maximum overflows",
			left:         2,
			right:        math.MaxFloat64,
			want:         math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:         "maximum times negative two overflows negatively",
			left:         math.MaxFloat64,
			right:        -2,
			want:         -math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:         "negative maximum times two overflows negatively",
			left:         -math.MaxFloat64,
			right:        2,
			want:         -math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:         "negative maximum times negative two overflows positively",
			left:         -math.MaxFloat64,
			right:        -2,
			want:         math.MaxFloat64,
			wantOverflow: true,
		},
		{
			name:  "negative maximum times one half",
			left:  -math.MaxFloat64,
			right: 0.5,
			want:  -math.MaxFloat64 / 2,
		},
		{
			name:  "maximum times zero",
			left:  math.MaxFloat64,
			right: 0,
			want:  0,
		},
		{
			name:  "smallest subnormal underflows without overflow",
			left:  math.SmallestNonzeroFloat64,
			right: 0.5,
			want:  0,
		},
		{
			name:  "explicit positive infinity",
			left:  math.Inf(1),
			right: 1,
			want:  math.Inf(1),
		},
		{
			name:  "explicit negative infinity",
			left:  math.Inf(-1),
			right: 1,
			want:  math.Inf(-1),
		},
		{
			name:  "infinity times zero produces NaN",
			left:  math.Inf(1),
			right: 0,
			want:  math.NaN(),
		},
		{
			name:  "NaN input",
			left:  math.NaN(),
			right: 1,
			want:  math.NaN(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, overflow := numeric.MultiplyOverflow(tc.left, tc.right)
			assert.Equal(t, tc.wantOverflow, overflow)
			if math.IsNaN(tc.want) {
				assert.True(t, math.IsNaN(got))
				return
			}
			assert.Equal(t, tc.want, got)
		})
	}
}
