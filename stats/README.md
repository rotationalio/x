# Stats

This package implements an _online_ computation of summary statistics meaning that the statistics are computed at each update without requiring the storage of the entire set of samples. This package implements a generic struct that can compute the mean, range (minimum, maximum), standard deviation, and variance of ints, floats, and any type whose underlying type is a float or int (of any size).

NOTE: the structure in this package is not thread-safe and needs to be protected with a mutex if used concurrently across multiple go routines.

## Usage

Create a statistics summary with the type and initial samples you want. Use `Update` to add more samples. For example, to compute stats for float64s:

```go
myStats := stats.New[float64](1.31, 3.94, 4.29, 2.30)
myStats.Update(7.21)

// Get distribution statistics
myStats.N() // int64: sample count
myStats.Mean() // float64: sample mean
myStats.StdDev() // float64: sample standard deviation
myStats.Minimum() // input type T: minimum sample
myStats.Maximum() // input type T: maximum sample
myStats.Range() // float64: maximum minus minimum
myStats.Total() // float64: sum of samples
myStats.Variance() // float64: sample variance
myStats.Overflow(stats.OverflowSquaresSum) // bool: whether square-sum overflowed
```

`Total()` and `Variance()` return float values. Use `Overflow(stats.OverflowTotal)` or `Overflow(stats.OverflowSquaresSum)` to inspect their sticky overflow flags; variance saturates at `MaxFloat64` when either input aggregate overflowed. `OverflowVariance` and `OverflowStdDev` combine the total and square-sum masks because both aggregates can affect those calculations.

If you'd like to use a different type, its underlying type must be an int or a float of any size. For example, to compute stats for `time.Distribution`:

```go
times := stats.New[time.Duration]()
```

## Serialization

You can marshal a statistics object as JSON, which will include the distributional values, e.g.:

```json
{
  "samples": 1000000,
  "total": -471.2672972730699,
  "squares": 999823.5614339677,
  "maximum": 4.671499986908815,
  "minimum": -4.962035104188279,
  "mean": -0.0004712672972730699,
  "stddev": 0.9999121657252907,
  "variance": 0.9998243391654413,
  "range": 9.633535091097094,
  "overflow_total": false,
  "overflow_squares_sum": false,
  "version": 1
}
```

The overflow keys identify which stored aggregates saturated and which derived values may be affected:

- `overflow_total` applies to `total`; `mean` is derived from that total, and both `variance` and `stddev` depend on it.
- `overflow_squares_sum` applies to `squares`; `variance` and `stddev` depend on that square sum.

`variance` is serialized as `MaxFloat64` when either aggregate overflowed. `stddev` is derived from variance when there are at least two samples; with fewer samples it remains zero. These flags do not describe overflow in `range`.

However, to unmarshal the object, you only need the `samples`, `total`, `squares`, `minimum`, and `maximum` keys since the other values can be computed with those values.

A statistics object can also be marshaled as a versioned binary array, which is a bit more compact and is what is used to `Value` and `Scan` the statistics into a database object.

## Legacy (before `v1.27.0`) serialization compatibility and versioning

New JSON includes `overflow_total`, `overflow_squares_sum`, and numeric `version: 1`; versionless JSON containing the stored aggregates and extrema remains readable. Non-finite floating-point values use the strings `"NaN"`, `"Infinity"`, or `"-Infinity"` so they remain valid JSON. The former `overflow` field is not supported; use the separate overflow keys instead.

Finite addition and multiplication report overflow according to IEEE 754-2019, clause 7.4: overflow occurs when the rounded result, as if the exponent range were unbounded, exceeds the finite range. Thus `MaxFloat64 + 1` rounds back to `MaxFloat64` and does not set an overflow flag. When IEEE overflow occurs during total or square-sum accumulation, the affected aggregate saturates at its finite limit. The functions document the standard at <https://standards.ieee.org/ieee/519/6210/>.

The current binary format starts with a one-byte version prefix and is 42 bytes long. Flag bit 0 records total overflow and bit 1 records square-sum overflow. Legacy 40-byte blobs remain readable and are upgraded the next time they are saved. Older package versions cannot read new binary or JSON writes. Legacy extrema already rounded through `float64` cannot be recovered.
