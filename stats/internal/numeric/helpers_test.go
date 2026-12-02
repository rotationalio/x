package numeric_test

import (
	"encoding/json"
	"testing"

	"go.rtnl.ai/x/assert"
	"go.rtnl.ai/x/stats/internal/numeric"
)

// Reserved non-finite tokens are distinguished from ordinary and malformed JSON values.
func TestIsJSONSpecialFloat(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "NaN", input: `"NaN"`, want: true},
		{name: "positive infinity", input: `"Infinity"`, want: true},
		{name: "negative infinity", input: `"-Infinity"`, want: true},
		{name: "finite number", input: `1.25`},
		{name: "ordinary string", input: `"1.25"`},
		{name: "other string", input: `"infinite"`},
		{name: "malformed string", input: `"unterminated`},
		{name: "empty token", input: ``},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := numeric.IsJSONSpecialFloat(json.RawMessage(tc.input))
			assert.Equal(t, tc.want, got)
		})
	}
}
