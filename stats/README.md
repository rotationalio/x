# Stats

This package implements an _online_ computation of summary statistics meaning that the statistics are computed at each update without requiring the storage of the entire set of samples. This package implements a generic struct that can compute the mean, range (minimum, maximum), standard deviation, and variance of ints, floats, and any type whose underlying type is a float or int (of any size).

NOTE: the structure in this package is not thread-safe and needs to be protected with a mutex if used concurrently across multiple go routines.

## Usage

Create a statistics data structure with the type you'd like to use. Then use the `Update` method to add samples. For example to compute stats for float64s:

```go
myStats := new(stats.Statistics[float64])
myStats.Update(1.31, 3.94, 4.29, 2.30, 7.21)

// Get distribution statistics
myStats.N()
myStats.Mean()
myStats.StdDev()
myStats.Minimum()
myStats.Maximum()
myStats.Range()
```

If you'd like to use a different type, its underlying type must be an int or a float of any size. For example, to compute stats for `time.Distribution`:

```go
times := new(stats.Statistics[time.Duration])
```

## Serialization

You can marshal a statistics object as JSON, which will include the distributional values, e.g.:

```json
{
  "maximum": 4.671499986908815,
  "mean": -0.0004712672972730699,
  "minimum": -4.962035104188279,
  "overflow": false,
  "range": 9.633535091097094,
  "samples": 1000000,
  "squares": 999823.5614339677,
  "stddev": 0.9999121657252907,
  "total": -471.2672972730699,
  "variance": 0.9998243391654413,
  "version": 1
}
```

However, to unmarshal the object, you only need the `samples`, `total`, `squares`, `minimum`, and `maximum` keys since the other values can be computed with those values.

A statistics object can also be marshaled as a versioned binary array, which is a bit more compact and is what is used to `Value` and `Scan` the statistics into a database object.

## Serialization compatibility to legacy format

New JSON includes `overflow` and a numeric `version` of `1`; versionless legacy JSON remains readable. Non-finite floating-point values are represented by the strings `"NaN"`, `"Infinity"`, or `"-Infinity"` so they remain valid JSON. An infinite legacy total is clamped to the finite limit and marks `overflow` as true.

The current binary format starts with a one-byte version prefix and is 42 bytes long. Legacy 40-byte blobs remain readable and are upgraded the next time they are saved. Older package versions cannot read new binary or JSON writes. Legacy extrema already rounded through `float64` cannot be recovered.

## Test coverage

Generate the combined coverage profile for `stats` and `stats/internal/numeric` from the repository root:

```sh
go test -count=1 ./stats/... -coverpkg=./stats/... -coverprofile=stats/coverage.out
go tool cover -func=stats/coverage.out
```

The current function-level report is **97.9% statement coverage** across `./stats/...`.

### `stats`

| Function                     | Coverage |
| ---------------------------- | -------: |
| `Statistics.numericOps`      |   100.0% |
| `isFinite`                   |   100.0% |
| `overflowAdd`                |   100.0% |
| `Statistics.Update`          |   100.0% |
| `Statistics.N`               |   100.0% |
| `Statistics.Total`           |   100.0% |
| `Statistics.Overflow`        |   100.0% |
| `Statistics.Mean`            |   100.0% |
| `Statistics.Variance`        |   100.0% |
| `Statistics.StdDev`          |   100.0% |
| `Statistics.Maximum`         |   100.0% |
| `Statistics.Minimum`         |   100.0% |
| `Statistics.Range`           |   100.0% |
| `Statistics.Append`          |   100.0% |
| `Statistics.IsZero`          |   100.0% |
| `Statistics.MarshalJSON`     |   100.0% |
| `Statistics.UnmarshalJSON`   |    97.2% |
| `isJSONSpecialFloat`         |    85.7% |
| `isJSONFloatField`           |   100.0% |
| `Statistics.MarshalBinary`   |   100.0% |
| `Statistics.UnmarshalBinary` |   100.0% |
| `Statistics.Scan`            |   100.0% |
| `Statistics.Value`           |   100.0% |
| `Statistics.String`          |   100.0% |

### `stats/internal/numeric`

| Function                        | Coverage |
| ------------------------------- | -------: |
| `numeric.For`                   |   100.0% |
| `numeric.Ops.Range`             |   100.0% |
| `numeric.Ops.JSONExtremum`      |   100.0% |
| `numeric.Ops.ParseJSONExtremum` |   100.0% |
| `numeric.Ops.EncodeExtremum`    |   100.0% |
| `numeric.Ops.DecodeExtremum`    |   100.0% |
| `numeric.Ops.LegacyExtremum`    |   100.0% |
| `numeric.JSONFloat`             |   100.0% |
| `numeric.ParseJSONFloat`        |   100.0% |
| `numeric.buildOps`              |    98.0% |
| `numeric.parseSignedJSON`       |    96.2% |
| `numeric.parseUnsignedJSON`     |    92.3% |
| `numeric.clampSigned`           |   100.0% |
| `numeric.clampUnsigned`         |   100.0% |
| `numeric.signedBounds`          |   100.0% |
| `numeric.unsignedMaximum`       |   100.0% |
| `numeric.isFinite`              |   100.0% |

The uncovered statements are defensive paths rather than missing supported behavior: `buildOps`'s unsupported-type fallback cannot be reached with the `Number` constraint, and malformed raw JSON or invalid numeric-token branches are rejected by `encoding/json` before `Statistics.UnmarshalJSON` can pass them to the parsers. The decoder's required-field failures and invalid field values are covered.
