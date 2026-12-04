package stats_test

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"sync"
	"testing"
	"time"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/stats"
)

var (
	dataMu        sync.Once
	testFloats    []float64
	testInts      []int64
	testDurations []time.Duration
)

const (
	testSeed = 512     // random seed ensures that we'll always get the same test data
	testN    = 1000000 // number of samples to generate
	delta    = 1e-9    // delta for comparison tests
)

func loadTestData() {
	dataMu.Do(func() {
		source := rand.NewSource(testSeed)
		r := rand.New(source)

		testFloats = make([]float64, testN)
		testInts = make([]int64, testN)
		testDurations = make([]time.Duration, testN)

		for i := range testN {
			testFloats[i] = r.NormFloat64()
			testInts[i] = r.Int63n(2400) + 320
			testDurations[i] = time.Duration(testFloats[i]*103.5+1200.00) * time.Millisecond
		}
	})
}

func ExampleStatistics() {
	// Test setup
	loadTestData()
	samples := testFloats

	// Example usage with float64 samples starts here.
	summary := stats.New[float64](samples...)

	data, _ := json.MarshalIndent(summary, "", "  ")
	fmt.Println(string(data))
	// Output:
	// {
	//   "samples": 1000000,
	//   "total": -471.2672972730699,
	//   "squares": 999823.5614339677,
	//   "maximum": 4.671499986908815,
	//   "minimum": -4.962035104188279,
	//   "mean": -0.0004712672972730699,
	//   "stddev": 0.9999121657252907,
	//   "variance": 0.9998243391654413,
	//   "range": 9.633535091097094,
	//   "overflow_total": false,
	//   "overflow_squares_sum": false,
	//   "version": 1
	// }
}

func TestNew(t *testing.T) {
	empty := stats.New[float64]()
	assert.True(t, empty.IsZero())

	got := stats.New[int16](-32768, 1, 32767)
	assert.Equal(t, int64(3), got.N())
	assert.Equal(t, int16(-32768), got.Minimum())
	assert.Equal(t, int16(32767), got.Maximum())
	assert.Equal(t, float64(0), got.Total())
	assert.Equal(t, float64(65535), got.Range())
}

func TestStatistics(t *testing.T) {
	loadTestData()

	t.Run("float64", func(t *testing.T) {
		stats := stats.New[float64](testFloats...)

		assert.Equal(t, int64(1000000), stats.N())
		assert.InDelta(t, -471.2672972730699, stats.Total(), delta)
		assert.InDelta(t, -0.0004712672972730699, stats.Mean(), delta)
		assert.InDelta(t, 0.9999121657252907, stats.StdDev(), delta)
		assert.InDelta(t, 0.9998243391654413, stats.Variance(), delta)
		assert.InDelta(t, 4.671499986908815, stats.Maximum(), delta)
		assert.InDelta(t, -4.962035104188279, stats.Minimum(), delta)
		assert.InDelta(t, 9.633535091097094, float64(stats.Range()), delta)
		checkNumericSummaryRoundTrip(t, stats, int64(len(testFloats)), -4.962035104188279, 4.671499986908815, -471.2672972730699, 9.633535091097094, delta)
	})

	t.Run("int64", func(t *testing.T) {
		stats := stats.New[int64](testInts...)

		assert.Equal(t, int64(1000000), stats.N())
		assert.InDelta(t, 1519201574, stats.Total(), delta)
		assert.InDelta(t, 1519.201574, stats.Mean(), delta)
		assert.InDelta(t, 692.8467630569978, stats.StdDev(), delta)
		assert.InDelta(t, 480036.6370785597, stats.Variance(), delta)
		assert.InDelta(t, 2719, stats.Maximum(), delta)
		assert.InDelta(t, 320, stats.Minimum(), delta)
		assert.InDelta(t, 2399, float64(stats.Range()), delta)
		checkNumericSummaryRoundTrip(t, stats, int64(len(testInts)), int64(320), int64(2719), 1519201574, 2399, delta)
	})

	t.Run("time.Duration", func(t *testing.T) {
		stats := stats.New[time.Duration](testDurations...)

		t.Log(strconv.FormatInt(int64(stats.Range()), 10))

		assert.Equal(t, int64(1000000), stats.N())
		assert.InDelta(t, time.Duration(1199451546000000), stats.Total(), 1e-3)
		assert.InDelta(t, 1.199451546e+09, stats.Mean(), 1e-3)
		assert.InDelta(t, 1.0349137617525254e+08, stats.StdDev(), 1e-3)
		assert.InDelta(t, 1.071046494264763e+16, stats.Variance(), 1e6)
		assert.InDelta(t, time.Duration(1683000000), stats.Maximum(), 1e-3)
		assert.InDelta(t, time.Duration(686000000), stats.Minimum(), 1e-3)
		assert.InDelta(t, time.Duration(997000000), float64(stats.Range()), 1e-3)
		checkNumericSummaryRoundTrip(t, stats, int64(len(testDurations)), time.Duration(686000000), time.Duration(1683000000), float64(time.Duration(1199451546000000)), float64(time.Duration(997000000)), 1e-3)
	})

	t.Run("float32", func(t *testing.T) {
		values := []float32{-1.5, 0.25, 2.5}
		checkNumericSummaryRoundTrip(t, stats.New(values...), int64(len(values)), -1.5, 2.5, 1.25, 4, delta)
	})

	t.Run("uint64", func(t *testing.T) {
		values := []uint64{2, 1 << 32, 9}
		checkNumericSummaryRoundTrip(t, stats.New(values...), int64(len(values)), 2, 1<<32, 4294967307, 4294967294, delta)
	})

	t.Run("uint16", func(t *testing.T) {
		values := []uint16{0, 32768, 65535}
		checkNumericSummaryRoundTrip(t, stats.New(values...), int64(len(values)), 0, 65535, 98303, 65535, delta)
	})

	t.Run("int16", func(t *testing.T) {
		values := []int16{-32768, 1, 32767}
		checkNumericSummaryRoundTrip(t, stats.New(values...), int64(len(values)), -32768, 32767, 0, 65535, delta)
	})
}

// A concrete numeric type retains its summary behavior through serialization.
func checkNumericSummaryRoundTrip[T stats.Number](t *testing.T, original *stats.Statistics[T], samples int64, minimum, maximum T, wantTotal, wantRange, delta float64) {
	t.Helper()

	verify := func(got *stats.Statistics[T]) {
		assert.Equal(t, samples, got.N())
		assert.Equal(t, minimum, got.Minimum())
		assert.Equal(t, maximum, got.Maximum())
		assert.InDelta(t, wantTotal, got.Total(), delta)
		assert.InDelta(t, wantRange, got.Range(), delta)
		assert.False(t, got.Overflow())
	}
	verify(original)

	binaryData, err := original.MarshalBinary()
	assert.Ok(t, err)
	fromBinary := stats.New[T]()
	assert.Ok(t, fromBinary.UnmarshalBinary(binaryData))
	verify(fromBinary)

	jsonData, err := json.Marshal(original)
	assert.Ok(t, err)
	fromJSON := stats.New[T]()
	assert.Ok(t, json.Unmarshal(jsonData, fromJSON))
	verify(fromJSON)
}

func TestNoOverflow(t *testing.T) {
	// Test that stats computations do not overflow (e.g. variance should always be
	// non-negative).
	t.Run("time.Duration", func(t *testing.T) {
		stats := new(stats.Statistics[time.Duration])
		n := 1000
		for i := range n {
			stats.Update(time.Duration(i) * time.Second)
		}
		assert.Equal(t, int64(n), stats.N())
		assert.GreaterEqual(t, 0.0, stats.Mean())
		assert.GreaterEqual(t, 0.0, stats.StdDev())
		assert.GreaterEqual(t, 0.0, stats.Variance())
		assert.Equal(t, float64(time.Duration(n-1)*time.Second), stats.Range())
	})
}

// Integer summaries must not narrow totals and ranges or round persisted extrema.
func TestIntegerRegressions(t *testing.T) {
	t.Run("AppendNegative", func(t *testing.T) {
		var src, dst stats.Statistics[int64]
		src.Update(-8, -3)

		dst.Append(&src)

		assert.Equal(t, int64(-3), dst.Maximum(),
			"an empty destination must adopt the source's negative maximum, not keep zero")
	})

	t.Run("Total", func(t *testing.T) {
		var s stats.Statistics[uint8]
		s.Update(255, 255)

		assert.Equal(t, float64(510), s.Total(),
			"the total must represent 255 + 255 without narrowing to uint8")
	})

	t.Run("Range", func(t *testing.T) {
		var s stats.Statistics[int8]
		s.Update(-128, 127)

		assert.Equal(t, float64(255), s.Range(),
			"the range must represent the full difference without narrowing to int8")
	})

	t.Run("UnsignedSerialization", func(t *testing.T) {
		// These extrema exercise unsigned binary and JSON paths beyond float64's exact range.
		const minimum uint64 = 1<<63 + 17
		const maximum uint64 = ^uint64(0)
		var src stats.Statistics[uint64]
		src.Update(minimum, maximum)

		binaryData, err := src.MarshalBinary()
		assert.Ok(t, err)
		var fromBinary stats.Statistics[uint64]
		assert.Ok(t, fromBinary.UnmarshalBinary(binaryData))
		assert.Equal(t, [2]uint64{minimum, maximum}, [2]uint64{fromBinary.Minimum(), fromBinary.Maximum()})

		jsonData, err := json.Marshal(&src)
		assert.Ok(t, err)
		var fromJSON stats.Statistics[uint64]
		assert.Ok(t, json.Unmarshal(jsonData, &fromJSON))
		assert.Equal(t, [2]uint64{minimum, maximum}, [2]uint64{fromJSON.Minimum(), fromJSON.Maximum()})
	})

	// These odd extrema cannot be represented exactly as float64.
	want := [2]int64{-(1<<53 + 1), 1<<53 + 1}
	var src stats.Statistics[int64]
	src.Update(want[:]...)

	t.Run("Binary", func(t *testing.T) {
		data, err := src.MarshalBinary()
		assert.Ok(t, err, "encode the integer summary as binary")

		var dst stats.Statistics[int64]
		assert.Ok(t, dst.UnmarshalBinary(data), "decode the binary integer summary")
		assert.Equal(t, want, [2]int64{dst.Minimum(), dst.Maximum()},
			"a binary round trip must preserve both integer extrema without rounding them through float64")
	})

	t.Run("JSON", func(t *testing.T) {
		data, err := json.Marshal(&src)
		assert.Ok(t, err, "encode the integer summary as JSON")

		var dst stats.Statistics[int64]
		assert.Ok(t, json.Unmarshal(data, &dst), "decode the JSON integer summary")
		assert.Equal(t, want, [2]int64{dst.Minimum(), dst.Maximum()},
			"a JSON round trip must preserve the exact integer extrema, even beyond 2^53")
	})

	t.Run("SQL", func(t *testing.T) {
		value, err := src.Value()
		assert.Ok(t, err, "encode the integer summary as a SQL value")

		var dst stats.Statistics[int64]
		assert.Ok(t, dst.Scan(value), "scan the persisted SQL value into a summary")
		assert.Equal(t, want, [2]int64{dst.Minimum(), dst.Maximum()},
			"the SQL Value/Scan round trip must preserve both large integer extrema exactly")
	})
}

// Overflow coverage distinguishes saturation and sticky state from ordinary rounding.
func TestOverflow(t *testing.T) {
	t.Run("Update", func(t *testing.T) {
		// Saturation must preserve its sign, and later cancellation cannot recover discarded magnitude.
		var positive stats.Statistics[float64]
		positive.Update(math.MaxFloat64, math.MaxFloat64)
		assert.Equal(t, math.MaxFloat64, positive.Total())
		assert.True(t, positive.Overflow())

		positive.Update(-math.MaxFloat64)
		assert.Equal(t, float64(0), positive.Total())
		assert.True(t, positive.Overflow(), "the overflow flag must remain set after later updates")

		var negative stats.Statistics[float64]
		negative.Update(-math.MaxFloat64, -math.MaxFloat64)
		assert.Equal(t, -math.MaxFloat64, negative.Total())
		assert.True(t, negative.Overflow())

		negative.Update(math.MaxFloat64)
		assert.Equal(t, float64(0), negative.Total())
		assert.True(t, negative.Overflow(), "the overflow flag must remain set after later updates")

		// This addition rounds at float64 precision but remains finite, so it is not overflow.
		var rounded stats.Statistics[float64]
		rounded.Update(float64(1<<53), 1)
		assert.Equal(t, float64(1<<53), rounded.Total())
		assert.False(t, rounded.Overflow(), "ordinary float64 rounding is not overflow")
	})

	t.Run("OverflowAccessorsAndMasks", func(t *testing.T) {
		var squareOnly stats.Statistics[float64]
		squareOnly.Update(math.MaxFloat64)

		assert.Equal(t, math.MaxFloat64, squareOnly.Total())
		assert.Equal(t, math.MaxFloat64, squareOnly.Variance(), "overflowed inputs saturate variance")
		assert.False(t, squareOnly.Overflow(stats.OverflowTotal))
		assert.True(t, squareOnly.Overflow(stats.OverflowSquaresSum))
		assert.True(t, squareOnly.Overflow(stats.OverflowVariance))
		assert.True(t, squareOnly.Overflow(stats.OverflowStdDev))
		assert.True(t, squareOnly.Overflow(stats.OverflowTotal, stats.OverflowSquaresSum))
		assert.True(t, squareOnly.Overflow(), "no mask checks either overflow flag")

		squareBinary, err := squareOnly.MarshalBinary()
		assert.Ok(t, err)
		var squareFromBinary stats.Statistics[float64]
		assert.Ok(t, squareFromBinary.UnmarshalBinary(squareBinary))
		assert.False(t, squareFromBinary.Overflow(stats.OverflowTotal))
		assert.True(t, squareFromBinary.Overflow(stats.OverflowSquaresSum))

		squareJSON, err := json.Marshal(&squareOnly)
		assert.Ok(t, err)
		assert.Contains(t, string(squareJSON), `"overflow_total":false`)
		assert.Contains(t, string(squareJSON), `"overflow_squares_sum":true`)
		assert.NotContains(t, string(squareJSON), `"overflow":`)
		var squareFromJSON stats.Statistics[float64]
		assert.Ok(t, json.Unmarshal(squareJSON, &squareFromJSON))
		assert.False(t, squareFromJSON.Overflow(stats.OverflowTotal))
		assert.True(t, squareFromJSON.Overflow(stats.OverflowSquaresSum))

		// A synthetic aggregate isolates total overflow from square-sum overflow.
		var empty stats.Statistics[float64]
		data, err := empty.MarshalBinary()
		assert.Ok(t, err)
		binary.LittleEndian.PutUint64(data[2:10], 1)
		binary.LittleEndian.PutUint64(data[10:18], math.Float64bits(math.MaxFloat64))
		var totalOnly, appendage stats.Statistics[float64]
		assert.Ok(t, totalOnly.UnmarshalBinary(data))
		assert.Ok(t, appendage.UnmarshalBinary(data))
		totalOnly.Append(&appendage)

		assert.Equal(t, math.MaxFloat64, totalOnly.Total())
		assert.Equal(t, math.MaxFloat64, totalOnly.Variance())
		assert.True(t, totalOnly.Overflow(stats.OverflowTotal))
		assert.False(t, totalOnly.Overflow(stats.OverflowSquaresSum))
		assert.True(t, totalOnly.Overflow(stats.OverflowVariance))
		assert.True(t, totalOnly.Overflow(stats.OverflowStdDev))
		assert.True(t, totalOnly.Overflow(stats.OverflowTotal, stats.OverflowVariance))
		assert.True(t, totalOnly.Overflow())

		totalBinary, err := totalOnly.MarshalBinary()
		assert.Ok(t, err)
		var fromBinary stats.Statistics[float64]
		assert.Ok(t, fromBinary.UnmarshalBinary(totalBinary))
		assert.True(t, fromBinary.Overflow(stats.OverflowTotal))
		assert.False(t, fromBinary.Overflow(stats.OverflowSquaresSum))

		totalJSON, err := json.Marshal(&totalOnly)
		assert.Ok(t, err)
		assert.Contains(t, string(totalJSON), `"overflow_total":true`)
		assert.Contains(t, string(totalJSON), `"overflow_squares_sum":false`)
		assert.NotContains(t, string(totalJSON), `"overflow":`)
		var fromJSON stats.Statistics[float64]
		assert.Ok(t, json.Unmarshal(totalJSON, &fromJSON))
		assert.True(t, fromJSON.Overflow(stats.OverflowTotal))
		assert.False(t, fromJSON.Overflow(stats.OverflowSquaresSum))
	})

	t.Run("SquareMultiplication", func(t *testing.T) {
		var got stats.Statistics[float64]
		got.Update(math.MaxFloat64)

		assert.Equal(t, math.MaxFloat64, got.Total(), "one sample must not overflow the total")
		assert.Equal(t, math.MaxFloat64, got.Variance())
		assert.False(t, got.Overflow(stats.OverflowTotal))
		assert.True(t, got.Overflow(stats.OverflowSquaresSum), "a finite sample whose square overflows must set the square flag")
		assertSquares(t, &got, math.MaxFloat64)
	})

	t.Run("SquareSum", func(t *testing.T) {
		// Each square is finite, but their sum exceeds float64's range.
		sample := math.Sqrt(math.MaxFloat64 * 0.75)
		var got stats.Statistics[float64]
		got.Update(sample, sample)

		assert.Equal(t, sample*2, got.Total(), "the sample total remains finite")
		assert.True(t, got.Overflow(), "adding finite squares beyond float64's range must set the flag")
		assertSquares(t, &got, math.MaxFloat64)
	})

	t.Run("AppendSquareSum", func(t *testing.T) {
		// Each summary has a finite square sum; merging them overflows that sum.
		sample := math.Sqrt(math.MaxFloat64 * 0.75)
		var left, right stats.Statistics[float64]
		left.Update(sample)
		right.Update(sample)
		assert.False(t, left.Overflow())
		assert.False(t, right.Overflow())

		left.Append(&right)

		assert.Equal(t, sample*2, left.Total())
		assert.True(t, left.Overflow(), "an overflowing square-sum merge must set the flag")
		assertSquares(t, &left, math.MaxFloat64)
		assert.False(t, right.Overflow(), "merging must not mutate the source summary")
	})

	t.Run("Append", func(t *testing.T) {
		// Separately accumulated totals saturate on merge and inherit source state.
		var left, right stats.Statistics[float64]
		left.Update(math.MaxFloat64)
		assert.True(t, left.Overflow(), "the finite sample's square already overflows")
		right.Update(math.MaxFloat64)
		assert.True(t, right.Overflow(), "the finite sample's square already overflows")
		left.Append(&right)
		assert.Equal(t, math.MaxFloat64, left.Total())
		assert.True(t, left.Overflow(), "an overflowing merge must preserve the flag")

		var source, destination stats.Statistics[float64]
		source.Update(math.MaxFloat64, math.MaxFloat64)
		destination.Append(&source)
		assert.True(t, destination.Overflow(), "a merge must inherit the source overflow flag")
		destination.Update(-math.MaxFloat64)
		assert.True(t, destination.Overflow(), "later updates must not clear an inherited flag")

		var ordinary stats.Statistics[float64]
		ordinary.Update(1)
		destination.Append(&ordinary)
		assert.True(t, destination.Overflow(), "appending to an overflowed receiver must keep its flag")
	})

	t.Run("Persistence", func(t *testing.T) {
		// Finite MaxFloat64 samples saturate their square sum and set sticky overflow.
		var got stats.Statistics[float64]
		got.Update(math.MaxFloat64, math.MaxFloat64)

		// All storage paths must preserve the saturated aggregates and overflow flag.
		verify := func(t *testing.T, got *stats.Statistics[float64]) {
			t.Helper()
			assert.Equal(t, math.MaxFloat64, got.Total())
			assert.True(t, got.Overflow(stats.OverflowTotal))
			assert.True(t, got.Overflow(stats.OverflowSquaresSum))
			assert.Equal(t, math.MaxFloat64, got.Variance())
			assertSquares(t, got, math.MaxFloat64)
		}

		binaryData, err := got.MarshalBinary()
		assert.Ok(t, err)
		var fromBinary stats.Statistics[float64]
		assert.Ok(t, fromBinary.UnmarshalBinary(binaryData))
		verify(t, &fromBinary)

		jsonData, err := json.Marshal(&got)
		assert.Ok(t, err)
		var fromJSON stats.Statistics[float64]
		assert.Ok(t, json.Unmarshal(jsonData, &fromJSON))
		verify(t, &fromJSON)

		sqlValue, err := got.Value()
		assert.Ok(t, err)
		var fromSQL stats.Statistics[float64]
		assert.Ok(t, fromSQL.Scan(sqlValue))
		verify(t, &fromSQL)
	})
}

// Range coverage checks exact integer reference arithmetic and floating-point saturation.
func TestRange(t *testing.T) {
	t.Run("IntegerDifference", func(t *testing.T) {
		// Derive the signed full-width difference without using Statistics' arithmetic.
		minimum := int64(-1 << 63)
		maximum := int64(1<<63 - 1)
		var s stats.Statistics[int64]
		s.Update(minimum, maximum)

		want := new(big.Int).Sub(big.NewInt(maximum), big.NewInt(minimum))
		wantFloat, _ := new(big.Float).SetInt(want).Float64()
		assert.Equal(t, wantFloat, s.Range())
	})

	t.Run("AdjacentLargeIntegers", func(t *testing.T) {
		var s stats.Statistics[int64]
		s.Update(1<<53, 1<<53+1)

		assert.Equal(t, float64(1), s.Range())
	})

	t.Run("Float32Spread", func(t *testing.T) {
		// Widening before subtraction keeps this spread finite beyond float32's range.
		var s stats.Statistics[float32]
		s.Update(-math.MaxFloat32, math.MaxFloat32)

		assert.Equal(t, float64(math.MaxFloat32)*2, s.Range())
		assert.False(t, s.Overflow(), "range overflow must not set the total overflow flag")
	})

	t.Run("Float64Saturates", func(t *testing.T) {
		// big.Float confirms the exact spread is larger than any finite float64.
		var s stats.Statistics[float64]
		s.Update(-math.MaxFloat64, math.MaxFloat64)

		maximum := new(big.Float).SetPrec(128).SetFloat64(math.MaxFloat64)
		minimum := new(big.Float).SetPrec(128).Neg(new(big.Float).SetPrec(128).SetFloat64(math.MaxFloat64))
		spread := new(big.Float).SetPrec(128).Sub(maximum, minimum)
		assert.Equal(t, 1, spread.Cmp(maximum), "big.Float confirms the exact spread exceeds float64")
		assert.Equal(t, math.MaxFloat64, s.Range())
		assert.True(t, s.Overflow(), "the finite samples overflow their square sum")
	})
}

// Legacy serialization fixtures cover loading old formats and upgrading on the next save.
func TestLegacySerialization(t *testing.T) {
	// These fixtures use the old binary layout and versionless JSON representation.
	legacyBinary := []byte{
		2, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 20, 64,
		0, 0, 0, 0, 0, 0, 42, 64,
		0, 0, 0, 0, 0, 0, 34, 64,
		0, 0, 0, 0, 0, 0, 16, 192,
	}
	legacyBinaryFirstByteOne := []byte{
		1, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 240, 63,
		0, 0, 0, 0, 0, 0, 240, 63,
		0, 0, 0, 0, 0, 0, 240, 63,
		0, 0, 0, 0, 0, 0, 240, 63,
	}
	legacyJSON := []byte(`{"samples":2,"total":5,"squares":13,"maximum":9,"minimum":-4}`)
	legacyZeroJSON := []byte(`{"samples":0,"total":0,"squares":0,"maximum":0,"minimum":0}`)
	legacyZeroBinary := make([]byte, 40)

	// Shared assertions describe the values that survived the legacy encoding exactly.
	assertLegacyValues := func(t *testing.T, got *stats.Statistics[int64]) {
		t.Helper()
		assert.Equal(t, int64(2), got.N())
		assert.Equal(t, float64(5), got.Total())
		assert.Equal(t, int64(9), got.Maximum())
		assert.Equal(t, int64(-4), got.Minimum())
		assert.False(t, got.Overflow())
	}

	t.Run("Binary", func(t *testing.T) {
		// Reading then saving upgrades the legacy payload to the versioned size and prefix.
		var got stats.Statistics[int64]
		assert.Ok(t, got.UnmarshalBinary(legacyBinary))
		assertLegacyValues(t, &got)

		upgraded, err := got.MarshalBinary()
		assert.Ok(t, err)
		assert.Equal(t, byte(1), upgraded[0])
		assert.Equal(t, 42, len(upgraded))
	})

	t.Run("BinaryFirstByteOne", func(t *testing.T) {
		// The legacy sample count shares the new version byte, so length must select the decoder.
		var got stats.Statistics[int64]
		assert.Ok(t, got.UnmarshalBinary(legacyBinaryFirstByteOne))
		assert.Equal(t, int64(1), got.N())
		assert.Equal(t, float64(1), got.Total())
		assert.Equal(t, int64(1), got.Maximum())
		assert.Equal(t, int64(1), got.Minimum())

		upgraded, err := got.MarshalBinary()
		assert.Ok(t, err)
		assert.Equal(t, byte(1), upgraded[0])
		assert.Equal(t, 42, len(upgraded))
	})

	t.Run("ZeroBinary", func(t *testing.T) {
		// A legacy all-zero blob must remain an empty summary after upgrade.
		var got stats.Statistics[int64]
		assert.Ok(t, got.UnmarshalBinary(legacyZeroBinary))
		assert.True(t, got.IsZero())

		upgraded, err := got.MarshalBinary()
		assert.Ok(t, err)
		assert.Equal(t, byte(1), upgraded[0])
		assert.Equal(t, 42, len(upgraded))
	})

	t.Run("SQLScan", func(t *testing.T) {
		var got stats.Statistics[int64]
		assert.Ok(t, got.Scan(legacyBinary))
		assertLegacyValues(t, &got)

		upgraded, err := got.Value()
		assert.Ok(t, err)
		assert.Equal(t, byte(1), upgraded.([]byte)[0])
	})

	t.Run("ZeroSQLScan", func(t *testing.T) {
		var got stats.Statistics[int64]
		assert.Ok(t, got.Scan(legacyZeroBinary))
		assert.True(t, got.IsZero())
	})

	t.Run("JSON", func(t *testing.T) {
		// The next JSON write adds the version and overflow metadata.
		var got stats.Statistics[int64]
		assert.Ok(t, json.Unmarshal(legacyJSON, &got))
		assertLegacyValues(t, &got)

		upgraded, err := json.Marshal(&got)
		assert.Ok(t, err)
		assert.Contains(t, string(upgraded), `"overflow_total":false`)
		assert.Contains(t, string(upgraded), `"overflow_squares_sum":false`)
		assert.NotContains(t, string(upgraded), `"overflow":`)
		assert.Contains(t, string(upgraded), `"version":1`)
	})

	t.Run("ZeroJSON", func(t *testing.T) {
		// Versionless zero summaries remain readable and are upgraded when saved.
		var got stats.Statistics[int64]
		assert.Ok(t, json.Unmarshal(legacyZeroJSON, &got))
		assert.True(t, got.IsZero())

		upgraded, err := json.Marshal(&got)
		assert.Ok(t, err)
		assert.Contains(t, string(upgraded), `"version":1`)
	})

	t.Run("UnsupportedJSONVersion", func(t *testing.T) {
		data := []byte(`{"version":2,"samples":0,"total":0,"squares":0,"maximum":0,"minimum":0}`)
		var got stats.Statistics[int64]
		err := json.Unmarshal(data, &got)
		assert.EqualError(t, err, "stats: unsupported JSON version 2")
	})

	t.Run("ClampsRoundedIntegerBounds", func(t *testing.T) {
		// The old float encoding rounded int64 limits to values outside their representable bounds.
		legacyBoundary := append([]byte(nil), legacyBinary...)
		binary.LittleEndian.PutUint64(legacyBoundary[24:32], math.Float64bits(math.Ldexp(1, 63)))
		var fromBinary stats.Statistics[int64]
		assert.Ok(t, fromBinary.UnmarshalBinary(legacyBoundary))
		assert.Equal(t, int64(1<<63-1), fromBinary.Maximum())

		boundaryJSON := []byte(`{"samples":1,"total":1,"squares":1,"maximum":9223372036854775808,"minimum":-9223372036854775809}`)
		var fromJSON stats.Statistics[int64]
		assert.Ok(t, json.Unmarshal(boundaryJSON, &fromJSON))
		assert.Equal(t, int64(1<<63-1), fromJSON.Maximum())
		assert.Equal(t, int64(-1<<63), fromJSON.Minimum())
	})

	t.Run("ClampsInfiniteLegacyTotal", func(t *testing.T) {
		// An infinite total in legacy storage signals overflow and clamps to the finite limit.
		legacyOverflow := append([]byte(nil), legacyBinary...)
		binary.LittleEndian.PutUint64(legacyOverflow[8:16], math.Float64bits(math.Inf(1)))
		var got stats.Statistics[int64]
		assert.Ok(t, got.UnmarshalBinary(legacyOverflow))
		assert.Equal(t, math.MaxFloat64, got.Total())
		assert.True(t, got.Overflow())

		// JSON accepts this exponent even though its value is outside float64's finite range.
		legacyJSON := []byte(`{"samples":2,"total":1e400,"squares":0,"maximum":9,"minimum":-4}`)
		var fromJSON stats.Statistics[int64]
		assert.Ok(t, json.Unmarshal(legacyJSON, &fromJSON))
		assert.Equal(t, math.MaxFloat64, fromJSON.Total())
		assert.True(t, fromJSON.Overflow(stats.OverflowTotal))
		assert.False(t, fromJSON.Overflow(stats.OverflowSquaresSum))

		legacySquares := append([]byte(nil), legacyBinary...)
		binary.LittleEndian.PutUint64(legacySquares[16:24], math.Float64bits(math.Inf(1)))
		var fromBinarySquares stats.Statistics[int64]
		assert.Ok(t, fromBinarySquares.UnmarshalBinary(legacySquares))
		assert.False(t, fromBinarySquares.Overflow(stats.OverflowTotal))
		assert.True(t, fromBinarySquares.Overflow(stats.OverflowSquaresSum))
	})
}

func TestAppend(t *testing.T) {
	loadTestData()

	t.Run("Combine", func(t *testing.T) {
		src := new(stats.Statistics[float64])
		src.Update(testFloats[:len(testFloats)/2]...)

		dst := new(stats.Statistics[float64])
		dst.Update(testFloats[len(testFloats)/2:]...)

		// Test values before append
		assert.Equal(t, int64(500000), dst.N())
		assert.InDelta(t, 174.87440039993456, dst.Total(), delta)
		assert.InDelta(t, 0.0003497488007998691, dst.Mean(), delta)
		assert.InDelta(t, 1.0002589687226628, dst.StdDev(), delta)
		assert.InDelta(t, 1.0005180045101252, dst.Variance(), delta)
		assert.InDelta(t, 4.3401303694346405, dst.Maximum(), delta)
		assert.InDelta(t, -4.962035104188279, dst.Minimum(), delta)
		assert.InDelta(t, 9.30216547362292, float64(dst.Range()), delta)

		assert.Equal(t, int64(500000), src.N())
		assert.InDelta(t, -646.1416976730367, src.Total(), delta)
		assert.InDelta(t, -0.0012922833953460733, src.Mean(), delta)
		assert.InDelta(t, 0.9995655683024451, src.StdDev(), delta)
		assert.InDelta(t, 0.9991313253357902, src.Variance(), delta)
		assert.InDelta(t, 4.671499986908815, src.Maximum(), delta)
		assert.InDelta(t, -4.285186672658051, src.Minimum(), delta)
		assert.InDelta(t, 8.956686659566866, float64(src.Range()), delta)

		// Append src into dst
		dst.Append(src)

		// Test values after append (values should have changed)
		assert.Equal(t, int64(1000000), dst.N())
		assert.InDelta(t, -471.26729727310214, dst.Total(), delta)
		assert.InDelta(t, -0.0004712672972730699, dst.Mean(), delta)
		assert.InDelta(t, 0.9999121657252703, dst.StdDev(), delta)
		assert.InDelta(t, 0.9998243391654004, dst.Variance(), delta)
		assert.InDelta(t, 4.671499986908815, dst.Maximum(), delta)
		assert.InDelta(t, -4.962035104188279, dst.Minimum(), delta)
		assert.InDelta(t, 9.633535091097094, float64(dst.Range()), delta)

		// Ensure src is unchanged
		assert.Equal(t, int64(500000), src.N())
		assert.InDelta(t, -646.1416976730367, src.Total(), delta)
		assert.InDelta(t, -0.0012922833953460733, src.Mean(), delta)
		assert.InDelta(t, 0.9995655683024451, src.StdDev(), delta)
		assert.InDelta(t, 0.9991313253357902, src.Variance(), delta)
		assert.InDelta(t, 4.671499986908815, src.Maximum(), delta)
		assert.InDelta(t, -4.285186672658051, src.Minimum(), delta)
		assert.InDelta(t, 8.956686659566866, float64(src.Range()), delta)

	})

	t.Run("Empty", func(t *testing.T) {
		t.Run("Src", func(t *testing.T) {
			src := new(stats.Statistics[float64])
			dst := new(stats.Statistics[float64])
			dst.Update(testFloats[len(testFloats)/2:]...)

			// Test values before append
			assert.Equal(t, int64(500000), dst.N())
			assert.InDelta(t, 174.87440039993456, dst.Total(), delta)
			assert.InDelta(t, 0.0003497488007998691, dst.Mean(), delta)
			assert.InDelta(t, 1.0002589687226628, dst.StdDev(), delta)
			assert.InDelta(t, 1.0005180045101252, dst.Variance(), delta)
			assert.InDelta(t, 4.3401303694346405, dst.Maximum(), delta)
			assert.InDelta(t, -4.962035104188279, dst.Minimum(), delta)
			assert.InDelta(t, 9.30216547362292, float64(dst.Range()), delta)

			assert.Equal(t, int64(0), src.N())
			assert.InDelta(t, 0, src.Total(), delta)
			assert.InDelta(t, 0, src.Mean(), delta)
			assert.InDelta(t, 0, src.StdDev(), delta)
			assert.InDelta(t, 0, src.Variance(), delta)
			assert.InDelta(t, 0, src.Maximum(), delta)
			assert.InDelta(t, 0, src.Minimum(), delta)
			assert.InDelta(t, 0, float64(src.Range()), delta)

			// Append src into dst
			dst.Append(src)

			// Test values after append (values should be unchanged)
			assert.Equal(t, int64(500000), dst.N())
			assert.InDelta(t, 174.87440039993456, dst.Total(), delta)
			assert.InDelta(t, 0.0003497488007998691, dst.Mean(), delta)
			assert.InDelta(t, 1.0002589687226628, dst.StdDev(), delta)
			assert.InDelta(t, 1.0005180045101252, dst.Variance(), delta)
			assert.InDelta(t, 4.3401303694346405, dst.Maximum(), delta)
			assert.InDelta(t, -4.962035104188279, dst.Minimum(), delta)
			assert.InDelta(t, 9.30216547362292, float64(dst.Range()), delta)

			assert.Equal(t, int64(0), src.N())
			assert.InDelta(t, 0, src.Total(), delta)
			assert.InDelta(t, 0, src.Mean(), delta)
			assert.InDelta(t, 0, src.StdDev(), delta)
			assert.InDelta(t, 0, src.Variance(), delta)
			assert.InDelta(t, 0, src.Maximum(), delta)
			assert.InDelta(t, 0, src.Minimum(), delta)
			assert.InDelta(t, 0, float64(src.Range()), delta)
		})

		t.Run("Dst", func(t *testing.T) {
			src := new(stats.Statistics[float64])
			dst := new(stats.Statistics[float64])
			src.Update(testFloats[len(testFloats)/2:]...)

			// Test values before append
			assert.Equal(t, int64(0), dst.N())
			assert.InDelta(t, 0, dst.Total(), delta)
			assert.InDelta(t, 0, dst.Mean(), delta)
			assert.InDelta(t, 0, dst.StdDev(), delta)
			assert.InDelta(t, 0, dst.Variance(), delta)
			assert.InDelta(t, 0, dst.Maximum(), delta)
			assert.InDelta(t, 0, dst.Minimum(), delta)
			assert.InDelta(t, 0, float64(dst.Range()), delta)

			assert.Equal(t, int64(500000), src.N())
			assert.InDelta(t, 174.87440039993456, src.Total(), delta)
			assert.InDelta(t, 0.0003497488007998691, src.Mean(), delta)
			assert.InDelta(t, 1.0002589687226628, src.StdDev(), delta)
			assert.InDelta(t, 1.0005180045101252, src.Variance(), delta)
			assert.InDelta(t, 4.3401303694346405, src.Maximum(), delta)
			assert.InDelta(t, -4.962035104188279, src.Minimum(), delta)
			assert.InDelta(t, 9.30216547362292, float64(src.Range()), delta)

			// Append src into dst
			dst.Append(src)

			// Test values after append
			assert.Equal(t, int64(500000), dst.N())
			assert.InDelta(t, 174.87440039993456, dst.Total(), delta)
			assert.InDelta(t, 0.0003497488007998691, dst.Mean(), delta)
			assert.InDelta(t, 1.0002589687226628, dst.StdDev(), delta)
			assert.InDelta(t, 1.0005180045101252, dst.Variance(), delta)
			assert.InDelta(t, 4.3401303694346405, dst.Maximum(), delta)
			assert.InDelta(t, -4.962035104188279, dst.Minimum(), delta)
			assert.InDelta(t, 9.30216547362292, float64(dst.Range()), delta)

			// Ensure src is unchanged
			assert.Equal(t, int64(500000), src.N())
			assert.InDelta(t, 174.87440039993456, src.Total(), delta)
			assert.InDelta(t, 0.0003497488007998691, src.Mean(), delta)
			assert.InDelta(t, 1.0002589687226628, src.StdDev(), delta)
			assert.InDelta(t, 1.0005180045101252, src.Variance(), delta)
			assert.InDelta(t, 4.3401303694346405, src.Maximum(), delta)
			assert.InDelta(t, -4.962035104188279, src.Minimum(), delta)
			assert.InDelta(t, 9.30216547362292, float64(src.Range()), delta)
		})
	})

}

func TestIsZero(t *testing.T) {
	t.Run("int64", func(t *testing.T) {
		stats := new(stats.Statistics[int64])
		assert.True(t, stats.IsZero())
		stats.Update(1)
		assert.False(t, stats.IsZero())
	})

	t.Run("uint64", func(t *testing.T) {
		stats := new(stats.Statistics[uint64])
		assert.True(t, stats.IsZero())
		stats.Update(1)
		assert.False(t, stats.IsZero())
	})

	t.Run("float64", func(t *testing.T) {
		stats := new(stats.Statistics[float64])
		assert.True(t, stats.IsZero())
		stats.Update(1.0)
		assert.False(t, stats.IsZero())
	})
}

func TestJSON(t *testing.T) {
	loadTestData()

	orig := new(stats.Statistics[float64])
	orig.Update(testFloats...)

	data, err := json.Marshal(orig)
	assert.Ok(t, err)

	cmpt := new(stats.Statistics[float64])
	err = json.Unmarshal(data, cmpt)
	assert.Ok(t, err)

	assert.Equal(t, orig.N(), cmpt.N())
	assert.InDelta(t, orig.Total(), cmpt.Total(), delta)
	assert.InDelta(t, orig.Mean(), cmpt.Mean(), delta)
	assert.InDelta(t, orig.StdDev(), cmpt.StdDev(), delta)
	assert.InDelta(t, orig.Variance(), cmpt.Variance(), delta)
	assert.InDelta(t, float64(orig.Maximum()), float64(cmpt.Maximum()), delta)
	assert.InDelta(t, float64(orig.Minimum()), float64(cmpt.Minimum()), delta)
	assert.InDelta(t, float64(orig.Range()), float64(cmpt.Range()), delta)
}

func TestOmitZero(t *testing.T) {
	// Test that the omitzero struct tag omits zero-valued statistics objects.
	type Stats struct {
		Measurements stats.Statistics[float64] `json:"stats,omitzero"`
	}

	stats := &Stats{
		Measurements: stats.Statistics[float64]{},
	}
	data, err := json.Marshal(stats)
	assert.Ok(t, err)
	assert.Equal(t, `{}`, string(data))

	stats.Measurements.Update(1.0)
	data, err = json.Marshal(stats)
	assert.Ok(t, err)
	assert.Contains(t, string(data), "stats")
}

func TestBadJSON(t *testing.T) {
	testCases := []struct {
		in       string
		obj      any
		expected string
	}{
		{
			in:       `{"foo":"NaN"}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing samples field`,
		},
		{
			in:       `{"total": 9.813435956500003, "squares": 103.123456789, "maximum": 15.45832771, "minimum": 5.51224787}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing samples field`,
		},
		{
			in:       `{"samples": 1000, "squares": 103.123456789, "maximum": 15.45832771, "minimum": 5.51224787}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing total field`,
		},
		{
			in:       `{"samples": 1000, "total": 9.813435956500003, "maximum": 15.45832771, "minimum": 5.51224787}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing squares field`,
		},
		{
			in:       `{"samples": 1000, "total": 9.813435956500003, "squares": 103.123456789, "minimum": 5.51224787}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing maximum field`,
		},
		{
			in:       `{"samples": 1000, "total": 9.813435956500003, "squares": 103.123456789, "maximum": 15.45832771}`,
			obj:      new(stats.Statistics[float64]),
			expected: `missing minimum field`,
		},
	}

	for i, tc := range testCases {
		err := json.Unmarshal([]byte(tc.in), &tc.obj)
		assert.EqualError(t, err, tc.expected, "expected an error on test case %d", i)
	}
}

func TestBinary(t *testing.T) {
	rand := rand.New(rand.NewSource(time.Now().UnixNano()))
	orig := new(stats.Statistics[float64])

	for i := 0; i < 10000; i++ {
		orig.Update(rand.NormFloat64()*4.21312 + 15.930541)
	}

	data, err := orig.MarshalBinary()
	assert.Ok(t, err)

	cmpt := new(stats.Statistics[float64])
	err = cmpt.UnmarshalBinary(data)
	assert.Ok(t, err)

	assert.Equal(t, orig.N(), cmpt.N())
	assert.InDelta(t, orig.Total(), cmpt.Total(), delta)
	assert.InDelta(t, orig.Mean(), cmpt.Mean(), delta)
	assert.InDelta(t, orig.StdDev(), cmpt.StdDev(), delta)
	assert.InDelta(t, orig.Variance(), cmpt.Variance(), delta)
	assert.InDelta(t, float64(orig.Maximum()), float64(cmpt.Maximum()), delta)
	assert.InDelta(t, float64(orig.Minimum()), float64(cmpt.Minimum()), delta)
	assert.InDelta(t, float64(orig.Range()), float64(cmpt.Range()), delta)

}

func TestString(t *testing.T) {
	loadTestData()
	stats := new(stats.Statistics[float64])
	stats.Update(testFloats...)

	str := stats.String()
	expected := "-0.000µ ± 1.000σ in [-4.962035104188279, 4.671499986908815] for 1000000 samples"
	assert.Equal(t, expected, str)
}

// A user-defined integer type exercises named-type serialization.
type namedSample int64

// JSON decode failures must leave an existing summary unchanged.
func TestUnmarshalJSONFailure(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "malformed document", input: `{`},
		{name: "missing minimum field", input: `{"samples":1,"total":1,"squares":1,"maximum":1}`},
		{name: "string version", input: `{"version":"1","samples":1,"total":1,"squares":1,"maximum":1,"minimum":1}`},
		{name: "non-number version", input: `{"version":true,"samples":1,"total":1,"squares":1,"maximum":1,"minimum":1}`},
		{name: "fractional version", input: `{"version":1.5,"samples":1,"total":1,"squares":1,"maximum":1,"minimum":1}`},
		{name: "fractional sample count", input: `{"samples":1.5,"total":1,"squares":1,"maximum":1,"minimum":1}`},
		{name: "string sample count", input: `{"samples":"1","total":1,"squares":1,"maximum":1,"minimum":1}`},
		{name: "invalid total", input: `{"samples":1,"total":"invalid","squares":1,"maximum":1,"minimum":1}`},
		{name: "string total", input: `{"samples":1,"total":"1","squares":1,"maximum":1,"minimum":1}`},
		{name: "string squares", input: `{"samples":1,"total":1,"squares":"1","maximum":1,"minimum":1}`},
		{name: "string maximum", input: `{"samples":1,"total":1,"squares":1,"maximum":"1","minimum":1}`},

		{name: "wrong total overflow type", input: `{"version":1,"samples":1,"total":1,"squares":1,"maximum":1,"minimum":1,"overflow_total":"false"}`},
		{name: "wrong square-sum overflow type", input: `{"version":1,"samples":1,"total":1,"squares":1,"maximum":1,"minimum":1,"overflow_squares_sum":"false"}`},
		{name: "string minimum", input: `{"samples":1,"total":1,"squares":1,"maximum":1,"minimum":"1"}`},
		{name: "invalid final extremum", input: `{"samples":1,"total":1,"squares":1,"maximum":1,"minimum":null}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Seed a non-zero receiver so partial decoding is visible.
			var got stats.Statistics[int64]
			got.Update(-4, 9)
			before, err := json.Marshal(&got)
			assert.Ok(t, err)

			// Every invalid payload must leave the receiver unchanged.
			err = json.Unmarshal([]byte(tc.input), &got)
			assert.Error(t, err, "expected malformed JSON to return an error")
			after, err := json.Marshal(&got)
			assert.Ok(t, err)
			assert.Equal(t, string(before), string(after), "failed decoding must not partially replace the summary")
		})
	}
}

// Binary decode failures must leave an existing summary unchanged.
func TestUnmarshalBinaryFailure(t *testing.T) {
	wrongVersion := make([]byte, 42)
	wrongVersion[0] = 2
	unknownFlags := make([]byte, 42)
	unknownFlags[0] = 1
	unknownFlags[1] = 4
	unknownFlagsWithOverflow := append([]byte(nil), unknownFlags...)
	unknownFlagsWithOverflow[1] = 5

	cases := []struct {
		name string
		data []byte
	}{
		{name: "empty payload", data: nil},
		{name: "wrong size", data: make([]byte, 41)},
		{name: "unsupported version", data: wrongVersion},
		{name: "unknown flags", data: unknownFlags},
		{name: "overflow with unknown flags", data: unknownFlagsWithOverflow},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Keep existing data to detect partial writes on validation errors.
			var got stats.Statistics[int64]
			got.Update(-4, 9)
			before, err := json.Marshal(&got)
			assert.Ok(t, err)

			err = got.UnmarshalBinary(tc.data)
			assert.Error(t, err)
			after, err := json.Marshal(&got)
			assert.Ok(t, err)
			assert.Equal(t, string(before), string(after), "failed decoding must not partially replace the summary")
		})
	}
}

// A fixed version-1 payload verifies field offsets, byte order, and integer extrema encoding.
func TestUnmarshalBinaryV1Fixture(t *testing.T) {
	fixture := []byte{
		1, 1,
		2, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 22, 64,
		0, 0, 0, 0, 0, 64, 62, 64,
		1, 0, 0, 0, 0, 0, 32, 0,
		255, 255, 255, 255, 255, 255, 223, 255,
	}
	// Decode independently authored bytes before checking the semantic values.
	var got stats.Statistics[int64]
	assert.Ok(t, got.UnmarshalBinary(fixture))

	assert.Equal(t, int64(2), got.N())
	assert.Equal(t, float64(5.5), got.Total())
	assert.Equal(t, int64(1<<53+1), got.Maximum())
	assert.Equal(t, int64(-(1<<53 + 1)), got.Minimum())
	assert.True(t, got.Overflow(stats.OverflowTotal))
	assert.False(t, got.Overflow(stats.OverflowSquaresSum))

	encoded, err := got.MarshalBinary()
	assert.Ok(t, err)
	assert.Equal(t, fixture, encoded)
}

// Named integer extrema remain exact through both supported serialization formats.
func TestNamedNumericSerialization(t *testing.T) {
	const minimum namedSample = -(1<<53 + 1)
	const maximum namedSample = 1<<53 + 1
	var original stats.Statistics[namedSample]
	original.Update(minimum, maximum)

	// Verify the binary representation retains both extrema exactly.
	binaryData, err := original.MarshalBinary()
	assert.Ok(t, err)
	var fromBinary stats.Statistics[namedSample]
	assert.Ok(t, fromBinary.UnmarshalBinary(binaryData))
	assert.Equal(t, minimum, fromBinary.Minimum())
	assert.Equal(t, maximum, fromBinary.Maximum())

	// Verify JSON preserves the same exact integer values.
	jsonData, err := json.Marshal(&original)
	assert.Ok(t, err)
	var fromJSON stats.Statistics[namedSample]
	assert.Ok(t, json.Unmarshal(jsonData, &fromJSON))
	assert.Equal(t, minimum, fromJSON.Minimum())
	assert.Equal(t, maximum, fromJSON.Maximum())
}

// SQL scanning accepts nil and rejects unsupported source types without changing state.
func TestScan(t *testing.T) {
	// Snapshot the summary before checking nil and unsupported scan sources.
	var got stats.Statistics[int64]
	got.Update(-4, 9)
	before, err := json.Marshal(&got)
	assert.Ok(t, err)

	assert.Ok(t, got.Scan(nil))
	err = got.Scan("not a blob")
	assert.Error(t, err, "expected a non-byte source to be rejected")

	after, err := json.Marshal(&got)
	assert.Ok(t, err)
	assert.Equal(t, string(before), string(after), "unsupported scans must not change the summary")
}

// Non-finite samples round-trip through JSON and binary without being mistaken for overflow.
func TestNonFiniteSerialization(t *testing.T) {
	cases := []struct {
		name  string
		value float64
		token string
	}{
		{name: "NaN", value: math.NaN(), token: `"NaN"`},
		{name: "positive infinity", value: math.Inf(1), token: `"Infinity"`},
		{name: "negative infinity", value: math.Inf(-1), token: `"-Infinity"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var original stats.Statistics[float64]
			original.Update(tc.value)
			assert.False(t, original.Overflow())

			// JSON encodes non-finite aggregates and extrema as reserved strings.
			jsonData, err := json.Marshal(&original)
			assert.Ok(t, err)
			assert.Contains(t, string(jsonData), `"total":`+tc.token)
			assert.Contains(t, string(jsonData), `"maximum":`+tc.token)
			assert.Contains(t, string(jsonData), `"minimum":`+tc.token)

			var fromJSON stats.Statistics[float64]
			assert.Ok(t, json.Unmarshal(jsonData, &fromJSON))
			assertFloatEqual(t, fromJSON.Total(), tc.value)
			assertFloatEqual(t, fromJSON.Maximum(), tc.value)
			assertFloatEqual(t, fromJSON.Minimum(), tc.value)
			assert.False(t, fromJSON.Overflow())

			// Binary storage preserves the IEEE values without setting total overflow.
			binaryData, err := original.MarshalBinary()
			assert.Ok(t, err)
			var fromBinary stats.Statistics[float64]
			assert.Ok(t, fromBinary.UnmarshalBinary(binaryData))
			assertFloatEqual(t, fromBinary.Total(), tc.value)
			assertFloatEqual(t, fromBinary.Maximum(), tc.value)
			assertFloatEqual(t, fromBinary.Minimum(), tc.value)
			assert.False(t, fromBinary.Overflow())
		})
	}

	// A flagged versioned JSON total is normalized; versionless infinite totals are normalized as overflow.
	var flagged stats.Statistics[float64]
	assert.Ok(t, json.Unmarshal([]byte(`{"version":1,"samples":1,"total":"Infinity","squares":0,"maximum":0,"minimum":0,"overflow_total":true,"overflow_squares_sum":false}`), &flagged))
	assert.Equal(t, math.MaxFloat64, flagged.Total())
	assert.True(t, flagged.Overflow(stats.OverflowTotal))
	assert.False(t, flagged.Overflow(stats.OverflowSquaresSum))

	var legacy stats.Statistics[float64]
	assert.Ok(t, json.Unmarshal([]byte(`{"samples":1,"total":"-Infinity","squares":0,"maximum":0,"minimum":0}`), &legacy))
	assert.Equal(t, -math.MaxFloat64, legacy.Total())
	assert.True(t, legacy.Overflow(stats.OverflowTotal))
	assert.False(t, legacy.Overflow(stats.OverflowSquaresSum))

}

// Appending an empty overflowed source transfers only its sticky overflow state.
func TestAppendEmptyOverflowSource(t *testing.T) {
	// This minimal v1 payload carries overflow state without any samples.
	data := make([]byte, 42)
	data[0] = 1
	data[1] = 1

	var source, destination stats.Statistics[float64]
	assert.Ok(t, source.UnmarshalBinary(data))
	destination.Update(2)
	destination.Append(&source)

	assert.Equal(t, int64(1), destination.N())
	assert.Equal(t, float64(2), destination.Total())
	assert.True(t, destination.Overflow())
}

// A source with a lower minimum updates only that destination bound.
func TestAppendMinimumOnly(t *testing.T) {
	var destination, source stats.Statistics[int64]
	destination.Update(0, 10)
	source.Update(-5, 8)

	destination.Append(&source)

	assert.Equal(t, int64(10), destination.Maximum())
	assert.Equal(t, int64(-5), destination.Minimum())
}

// Internal cache initialization must not change the public zero-value contract.
func TestIsZeroAfterOpsInitialization(t *testing.T) {
	// Trigger lazy operation lookup without adding statistical data.
	var zero stats.Statistics[int64]
	assert.True(t, zero.IsZero())
	assert.Equal(t, float64(0), zero.Range())
	assert.True(t, zero.IsZero())

	_, err := zero.MarshalBinary()
	assert.Ok(t, err)
	_, err = json.Marshal(&zero)
	assert.Ok(t, err)
	assert.True(t, zero.IsZero())
}

// The JSON aggregate exposes the square sum without adding a public accessor.
func assertSquares(t *testing.T, summary *stats.Statistics[float64], want float64) {
	t.Helper()
	data, err := json.Marshal(summary)
	assert.Ok(t, err)

	var decoded struct {
		Squares float64 `json:"squares"`
	}
	assert.Ok(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, want, decoded.Squares)
}

// NaN compares unequal to itself; infinities require exact sign matching.
func assertFloatEqual(t *testing.T, got, want float64) {
	t.Helper()
	if math.IsNaN(want) {
		assert.True(t, math.IsNaN(got), "got %v, want NaN", got)
		return
	}
	assert.Equal(t, want, got)
}

func BenchmarkStatistics_Update(b *testing.B) {
	b.Run("float64", func(b *testing.B) {
		rand42 := rand.New(rand.NewSource(42))
		stats := new(stats.Statistics[float64])
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			val := rand42.Float64()
			stats.Update(val)
		}
	})

	b.Run("int64", func(b *testing.B) {
		rand42 := rand.New(rand.NewSource(42))
		stats := new(stats.Statistics[int64])
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			val := rand42.Int63n(2400) + 320
			stats.Update(val)
		}
	})

	b.Run("time.Duration", func(b *testing.B) {
		rand42 := rand.New(rand.NewSource(42))
		stats := new(stats.Statistics[time.Duration])
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			val := time.Duration(rand42.Float64()*103.5+1200.00) * time.Millisecond
			stats.Update(val)
		}
	})
}

func BenchmarkStatistics_Sequential(b *testing.B) {
	loadTestData()

	b.Run("float64", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[float64])
			for _, val := range testFloats {
				stats.Update(val)
			}
		}
	})

	b.Run("int64", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[int64])
			for _, val := range testInts {
				stats.Update(val)
			}
		}
	})

	b.Run("time.Duration", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[time.Duration])
			for _, val := range testDurations {
				stats.Update(val)
			}
		}
	})
}

// Decoding into a reused value must not allocate. The value is reset to its
// zero state each run so UnmarshalBinary looks up the shared numeric
// operations, as it does for every freshly declared summary.
func TestStatistics_UnmarshalBinaryZeroAllocs(t *testing.T) {
	for _, tc := range []struct {
		name string
		test func(*testing.T)
	}{
		// Cover all underlying numeric types accepted by [stats.Number].
		{name: "int", test: checkUnmarshalBinaryAllocs[int]},
		{name: "int8", test: checkUnmarshalBinaryAllocs[int8]},
		{name: "int16", test: checkUnmarshalBinaryAllocs[int16]},
		{name: "int32", test: checkUnmarshalBinaryAllocs[int32]},
		{name: "int64", test: checkUnmarshalBinaryAllocs[int64]},
		{name: "uint", test: checkUnmarshalBinaryAllocs[uint]},
		{name: "uint8", test: checkUnmarshalBinaryAllocs[uint8]},
		{name: "byte", test: checkUnmarshalBinaryAllocs[byte]},
		{name: "uint16", test: checkUnmarshalBinaryAllocs[uint16]},
		{name: "uint32", test: checkUnmarshalBinaryAllocs[uint32]},
		{name: "uint64", test: checkUnmarshalBinaryAllocs[uint64]},
		{name: "float32", test: checkUnmarshalBinaryAllocs[float32]},
		{name: "float64", test: checkUnmarshalBinaryAllocs[float64]},
		// [time.Duration] has the same underlying type as int64.
		{name: "time.Duration", test: checkUnmarshalBinaryAllocs[time.Duration]},
	} {
		t.Run(tc.name, tc.test)
	}
}

// Checks that [stats.Statistics.UnmarshalBinary] does not allocate for a given
// numeric type after warming the type's operations cache.
func checkUnmarshalBinaryAllocs[T stats.Number](t *testing.T) {
	t.Helper()

	// Warm cache
	source := new(stats.Statistics[T])
	source.Update(T(1), T(2), T(3))
	data, err := source.MarshalBinary()
	assert.Ok(t, err)
	assert.Equal(t, 42, len(data))

	// Decode into a new value must not allocate.
	decoded := new(stats.Statistics[T])
	var decodeErr error
	allocs := testing.AllocsPerRun(1000, func() {
		*decoded = stats.Statistics[T]{}
		if err := decoded.UnmarshalBinary(data); err != nil {
			decodeErr = err
		}
	})
	assert.Ok(t, decodeErr)
	assert.Equal(t, float64(0), allocs)
}

// Checks that [stats.Statistics.Update] does not allocate for bulk load of
// numeric values. Allocation does not depend on how many samples Update
// receives, so a short prefix of the test data keeps the test fast under
// coverage and the race detector.
func TestStatistics_BulkLoadZeroAllocs(t *testing.T) {
	loadTestData()

	const (
		samples = 1000
		runs    = 100
	)

	t.Run("float64", func(t *testing.T) {
		allocs := testing.AllocsPerRun(runs, func() {
			stats := new(stats.Statistics[float64])
			stats.Update(testFloats[:samples]...)
		})
		assert.Equal(t, float64(0), allocs)
	})

	t.Run("int64", func(t *testing.T) {
		allocs := testing.AllocsPerRun(runs, func() {
			stats := new(stats.Statistics[int64])
			stats.Update(testInts[:samples]...)
		})
		assert.Equal(t, float64(0), allocs)
	})

	t.Run("time.Duration", func(t *testing.T) {
		allocs := testing.AllocsPerRun(runs, func() {
			stats := new(stats.Statistics[time.Duration])
			stats.Update(testDurations[:samples]...)
		})
		assert.Equal(t, float64(0), allocs)
	})
}

func BenchmarkStatistics_BulkLoad(b *testing.B) {
	loadTestData()

	b.Run("float64", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[float64])
			stats.Update(testFloats...)
		}
	})

	b.Run("int64", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[int64])
			stats.Update(testInts...)
		}
	})

	b.Run("time.Duration", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			stats := new(stats.Statistics[time.Duration])
			stats.Update(testDurations...)
		}
	})
}
