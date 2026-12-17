package workflows

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/config"
	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/timeouts"
)

func TestNewPreprocessingPolicies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		cfg  config.PreprocessingActivityTimeouts
		want policies
	}{
		{
			name: "Uses defaults for empty values",
			cfg:  config.PreprocessingActivityTimeouts{},
			want: defaultPolicies(),
		},
		{
			name: "Uses defaults for zero values",
			cfg: config.PreprocessingActivityTimeouts{
				Local:      "0",
				Filesystem: "0s",
				APIS:       "0m",
				APISPoll:   "0h",
			},
			want: defaultPolicies(),
		},
		{
			name: "Uses forever for negative values",
			cfg: config.PreprocessingActivityTimeouts{
				Local:      "-1",
				Filesystem: "-1s",
				APIS:       "-10m",
				APISPoll:   "-1",
			},
			want: policies{
				localTimeout:            timeouts.Forever,
				longLivedRequestTimeout: defaultLongLivedRequestTimeout,
				filesystemTimeout:       timeouts.Forever,
				apisTimeout:             timeouts.Forever,
				apisPollTimeout:         timeouts.Forever,
			},
		},
		{
			name: "Uses configured positive values",
			cfg: config.PreprocessingActivityTimeouts{
				Local:      "30s",
				Filesystem: "6h",
				APIS:       "5m",
				APISPoll:   "12h",
			},
			want: policies{
				localTimeout:            30 * time.Second,
				longLivedRequestTimeout: defaultLongLivedRequestTimeout,
				filesystemTimeout:       6 * time.Hour,
				apisTimeout:             5 * time.Minute,
				apisPollTimeout:         12 * time.Hour,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, newPreprocessingPolicies(tc.cfg), tc.want)
		})
	}
}

func TestNewPoststoragePolicies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		cfg  config.PoststorageActivityTimeouts
		want policies
	}{
		{
			name: "Uses defaults for empty values",
			cfg:  config.PoststorageActivityTimeouts{},
			want: defaultPolicies(),
		},
		{
			name: "Uses defaults for zero values",
			cfg: config.PoststorageActivityTimeouts{
				LongLivedRequest: "0",
				Filesystem:       "0s",
				APIS:             "0m",
				APISPoll:         "0h",
			},
			want: defaultPolicies(),
		},
		{
			name: "Uses forever for negative values",
			cfg: config.PoststorageActivityTimeouts{
				LongLivedRequest: "-1",
				Filesystem:       "-1",
				APIS:             "-10m",
				APISPoll:         "-1",
			},
			want: policies{
				localTimeout:            defaultLocalTimeout,
				longLivedRequestTimeout: timeouts.Forever,
				filesystemTimeout:       timeouts.Forever,
				apisTimeout:             timeouts.Forever,
				apisPollTimeout:         timeouts.Forever,
			},
		},
		{
			name: "Uses configured positive values",
			cfg: config.PoststorageActivityTimeouts{
				LongLivedRequest: "3h",
				Filesystem:       "4h",
				APIS:             "45m",
				APISPoll:         "1h30m",
			},
			want: policies{
				localTimeout:            defaultLocalTimeout,
				longLivedRequestTimeout: 3 * time.Hour,
				filesystemTimeout:       4 * time.Hour,
				apisTimeout:             45 * time.Minute,
				apisPollTimeout:         90 * time.Minute,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, newPoststoragePolicies(tc.cfg), tc.want)
		})
	}
}
