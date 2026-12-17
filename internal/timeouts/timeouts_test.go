package timeouts_test

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/timeouts"
)

func TestParse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		value   string
		want    time.Duration
		wantErr string
	}{
		{name: "Empty string", value: "", want: 0},
		{name: "Whitespace", value: "  ", want: 0},
		{name: "Bare zero", value: "0", want: 0},
		{name: "Zero duration", value: "0s", want: 0},
		{name: "Bare negative number", value: "-1", want: -1},
		{name: "Negative duration", value: "-5m", want: -5 * time.Minute},
		{name: "Seconds", value: "90s", want: 90 * time.Second},
		{name: "Minutes", value: "30m", want: 30 * time.Minute},
		{name: "Hours", value: "4h", want: 4 * time.Hour},
		{name: "Compound duration", value: "1h30m", want: 90 * time.Minute},
		{
			name:    "Positive number without unit",
			value:   "10",
			wantErr: `invalid value "10", missing time unit (e.g. "s", "m", "h")`,
		},
		{
			name:    "Invalid string",
			value:   "forever",
			wantErr: `invalid value "forever", must be a duration (e.g. "30m", "2h") or a negative number`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := timeouts.Parse(tc.value)
			if tc.wantErr != "" {
				assert.Error(t, err, tc.wantErr)
				return
			}
			assert.NilError(t, err)
			assert.Equal(t, got, tc.want)
		})
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	const def = 2 * time.Hour

	for _, tc := range []struct {
		name  string
		value string
		want  time.Duration
	}{
		{name: "Empty uses default", value: "", want: def},
		{name: "Zero uses default", value: "0", want: def},
		{name: "Zero duration uses default", value: "0s", want: def},
		{name: "Bare negative number is forever", value: "-1", want: timeouts.Forever},
		{name: "Negative duration is forever", value: "-10m", want: timeouts.Forever},
		{name: "Positive duration", value: "6h", want: 6 * time.Hour},
		{name: "Invalid value uses default", value: "1d", want: def},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, timeouts.Resolve(tc.value, def), tc.want)
		})
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	t.Run("Valid values", func(t *testing.T) {
		t.Parallel()

		err := timeouts.Validate("Test",
			timeouts.Field{Name: "A", Value: ""},
			timeouts.Field{Name: "B", Value: "0"},
			timeouts.Field{Name: "C", Value: "-1"},
			timeouts.Field{Name: "D", Value: "30m"},
		)
		assert.NilError(t, err)
	})

	t.Run("Invalid values", func(t *testing.T) {
		t.Parallel()

		err := timeouts.Validate("Test",
			timeouts.Field{Name: "A", Value: "10"},
			timeouts.Field{Name: "B", Value: "2h"},
			timeouts.Field{Name: "C", Value: "1d"},
		)
		assert.Error(t, err, `Test.A: invalid value "10", missing time unit (e.g. "s", "m", "h")
Test.C: invalid value "1d", must be a duration (e.g. "30m", "2h") or a negative number`)
	})
}
