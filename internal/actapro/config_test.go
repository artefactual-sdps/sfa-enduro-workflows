// #nosec:101 -- test credentials only
package actapro_test

import (
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/actapro"
)

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  actapro.Config
		wantErr string
	}{
		{
			name: "valid config",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      actapro.DefaultTimeout,
				PollInterval: actapro.DefaultPollInterval,
				Token:        "mock-token",
			},
		},
		{
			name: "missing URL",
			config: actapro.Config{
				Timeout:      actapro.DefaultTimeout,
				PollInterval: actapro.DefaultPollInterval,
			},
			wantErr: "ACTApro.URL: missing required value",
		},
		{
			name: "negative timeout",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      -1 * time.Second,
				PollInterval: actapro.DefaultPollInterval,
			},
			wantErr: "ACTApro.Timeout: value -1s is less than 0",
		},
		{
			name: "zero poll interval",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      actapro.DefaultTimeout,
				PollInterval: 0,
			},
			wantErr: "ACTApro.PollInterval: value 0s is less than or equal to 0",
		},
		{
			name: "negative poll interval",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      actapro.DefaultTimeout,
				PollInterval: -1 * time.Second,
			},
			wantErr: "ACTApro.PollInterval: value -1s is less than or equal to 0",
		},
		{
			name: "invalid OIDC config",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      actapro.DefaultTimeout,
				PollInterval: actapro.DefaultPollInterval,
				OIDC: actapro.ConfigOIDC{
					Enabled: true,
				},
			},
			wantErr: `ACTApro.OIDC:
missing OIDC providerURL or tokenURL
missing OIDC client ID
missing OIDC resource owner credentials`,
		},
		{
			name: "valid OIDC config",
			config: actapro.Config{
				URL:          "http://actapro.example.test",
				Timeout:      actapro.DefaultTimeout,
				PollInterval: actapro.DefaultPollInterval,
				OIDC: actapro.ConfigOIDC{
					Enabled:   true,
					TokenURL:  "https://oidc.example.test/token",
					ClientID:  "actapro",
					Username:  "test-user",
					Password:  "test-password",
					GrantType: "password",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.config.Validate()
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}

			assert.NilError(t, err)
		})
	}
}
