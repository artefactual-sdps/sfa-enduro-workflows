// #nosec:101 -- test credentials only
package actapro_test

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/artefactual-sdps/sfa-enduro-workflows/internal/actapro"
)

func TestConfigOIDCValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  actapro.ConfigOIDC
		wantErr string
	}{
		{
			name: "valid OIDC default password grant config",
			config: actapro.ConfigOIDC{
				Enabled:  true,
				TokenURL: "https://oidc.example.test/token",
				ClientID: "actapro",
				Username: "test-user",
				Password: "test-password",
			},
		},
		{
			name: "valid OIDC AD grant config",
			config: actapro.ConfigOIDC{
				Enabled:      true,
				TokenURL:     "https://oidc.example.test/token",
				GrantType:    "ad",
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				Username:     "test-user",
				Password:     "test-password",
			},
		},
		{
			name:   "invalid OIDC config",
			config: actapro.ConfigOIDC{Enabled: true},
			wantErr: `missing OIDC providerURL or tokenURL
missing OIDC client ID
missing OIDC resource owner credentials`,
		},
		{
			name: "invalid grant type",
			config: actapro.ConfigOIDC{
				Enabled:      true,
				TokenURL:     "https://oidc.example.test/token",
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				GrantType:    "custom",
			},
			wantErr: "GrantType: invalid value \"custom\"",
		},
		{
			name: "missing username for password grant type",
			config: actapro.ConfigOIDC{
				Enabled:   true,
				TokenURL:  "https://oidc.example.test/token",
				ClientID:  "actapro",
				Password:  "test-password",
				GrantType: "password",
			},
			wantErr: "missing OIDC resource owner credentials",
		},
		{
			name: "missing password for password grant type",
			config: actapro.ConfigOIDC{
				Enabled:   true,
				TokenURL:  "https://oidc.example.test/token",
				ClientID:  "actapro",
				Username:  "test-user",
				GrantType: "password",
			},
			wantErr: "missing OIDC resource owner credentials",
		},
		{
			name: "missing client ID for AD grant type",
			config: actapro.ConfigOIDC{
				Enabled:      true,
				TokenURL:     "https://oidc.example.test/token",
				ClientSecret: "client-secret",
				GrantType:    "ad",
			},
			wantErr: "missing OIDC clientID",
		},
		{
			name: "missing client secret for AD grant type",
			config: actapro.ConfigOIDC{
				Enabled:   true,
				TokenURL:  "https://oidc.example.test/token",
				ClientID:  "client-id",
				GrantType: "ad",
			},
			wantErr: "missing OIDC clientSecret",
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

func TestConfigOIDCTokenProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		config          actapro.ConfigOIDC
		wantNilProvider bool
		wantErr         string
	}{
		{
			name: "valid OIDC password grant config",
			config: actapro.ConfigOIDC{
				Enabled:  true,
				TokenURL: "https://oidc.example.test/token",
				ClientID: "actapro",
				Username: "test-user",
				Password: "test-password",
			},
		},
		{
			name: "valid OIDC AD grant config",
			config: actapro.ConfigOIDC{
				Enabled:      true,
				TokenURL:     "https://oidc.example.test/token",
				GrantType:    "ad",
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				Username:     "test-user",
				Password:     "test-password",
			},
		},
		{
			name: "rejects invalid grant type",
			config: actapro.ConfigOIDC{
				Enabled:      true,
				TokenURL:     "https://oidc.example.test/token",
				GrantType:    "custom",
				ClientID:     "client-id",
				ClientSecret: "client-secret",
			},
			wantErr: "OIDC GrantType: invalid value \"custom\"",
		},
		{
			name: "returns nil provider when OIDC is disabled",
			config: actapro.ConfigOIDC{
				Enabled: false,
			},
			wantNilProvider: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			provider, err := tt.config.TokenProvider(context.Background())
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}

			assert.NilError(t, err)

			if tt.wantNilProvider {
				assert.Assert(t, provider == nil)
			} else {
				assert.Assert(t, provider != nil)
			}
		})
	}
}
