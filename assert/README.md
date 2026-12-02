# Assertion Helpers

Because this is a library, we prefer to have no dependencies including our usual test
dependencies (e.g. testify require). So we have some basic assertion helpers for tests.

See: <https://github.com/benbjohnson/testing>

Usage:

```go
import "go.rtnl.ai/x/assert"

func TestMyFunc(t *testing.T) {
    // Basic assertion of a condition
    assert.Assert(t, 2+2 == 4, "ensure addition works")

    // Assert true or false
    assert.True(t, 2+2 == 4, "should be equal")
    assert.False(t, 2+1 == 4, "should not be equal")

    // For a function that returns an error, ensure no error is returned
    assert.Ok(t, MyFunc(), "expected error to be nil")

    // Test equality
    assert.Equals(t, expected, actual)

    // Test the error is a specific error target
    assert.ErrorIs(t, err, MyError)

    // Tests that a string contains a substring
    assert.Contains(t, "foo bar", "bar", "expected the word 'bar'")

    // Test that a string does NOT contain a substring
    assert.NotContains(t, "foo bar", "baz", "should not contain 'baz'")

    // Test that a function panics with a specific value
    assert.PanicsWithValue(t, "boom", func() {
        panic("boom")
    }, "panic value should be 'boom'")

    // Test that an error matches a specific error type
    err := MyErrorFunc()
    assert.ErrorAs(t, err, &MyError, "error should be of type MyError")
}
```
