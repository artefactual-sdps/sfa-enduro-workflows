package actapro

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"

	"go.artefactual.dev/tools/clientauth"
	"golang.org/x/oauth2"
)

var validGrantTypes = []string{
	"password",
	"ad",
}

type ConfigOIDC struct {
	Enabled bool

	// ProviderURL is the OIDC issuer URL for endpoint discovery.
	// Ignored when TokenURL is set. Either ProviderURL or TokenURL must be
	// set.
	ProviderURL string

	// TokenURL is the token endpoint. Discovered from ProviderURL if empty.
	// Either ProviderURL or TokenURL must be set.
	TokenURL string

	// GrantType sets the grant_type sent in the token request. Supported values
	// are:
	// - "password" (default) for the resource owner password credentials flow .
	// - "ad" for the ACTRAPro "AD" grant type. The underlying grant type is
	//   client_credentials, but the grant_type parameter is set to "ad".
	GrantType string

	// ClientID and ClientSecret are required for the "ad" grant type.
	// ClientID is required but ClientSecret is optional for the "password"
	// grant_type.
	ClientID     string
	ClientSecret string

	// Username and Password are required access credentials sent in the
	// token request as form parameters.
	Username string
	Password string

	// Scopes are optional token scopes.
	Scopes []string

	// AuthStyle is an optional override for the token endpoint auth style,
	// which is either HTTP Basic Auth or POST body params. If empty, the
	// default is to auto-detect the auth style expected by the endpoint.
	//
	// Auto-detection tries HTTP Basic Auth first and, if that fails, retries
	// with the client credentials in the POST body, so credentials may be sent
	// more than once. Explicitly set [oauth2.AuthStyleInHeader] to avoid this.
	//
	// AuthStyle is ignored by the password grant type.
	AuthStyle oauth2.AuthStyle

	// Audience is an optional audience endpoint parameter — identifying the
	// intended recipient of a token, which should verify that its own
	// identifier matches.
	//
	// If set, this value takes precedence over an "audience" value in
	// EndpointParams.
	//
	// Audience is ignored by the password grant type.
	Audience string

	// EndpointParams specifies optional additional form parameters to add to
	// the token request.
	//
	// EndpointParams is ignored by the password grant type.
	EndpointParams url.Values

	// TokenExpiryLeeway is a safety window to refresh tokens before expiry.
	TokenExpiryLeeway       time.Duration
	RetryMaxAttempts        int           // Total token endpoint attempts.
	RetryInitialInterval    time.Duration // Initial retry backoff.
	RetryMaxInterval        time.Duration // Upper bound for retry backoff.
	RetryBackoffCoefficient float64       // Exponential backoff multiplier.
}

func (c ConfigOIDC) Validate() error {
	var err error
	if c.Enabled {
		if c.GrantType != "" && !slices.Contains(validGrantTypes, c.GrantType) {
			err = errors.Join(err, fmt.Errorf("GrantType: invalid value %q", c.GrantType))
		}

		if c.GrantType == "ad" {
			cfg := c.adGrantConfig()
			err = errors.Join(err, cfg.Validate())
		} else {
			cfg := c.passwordGrantConfig()
			err = errors.Join(err, cfg.Validate())
		}
	}
	return err
}

//nolint:staticcheck // ACTApro DEV requires the legacy password grant.
func (c ConfigOIDC) passwordGrantConfig() clientauth.OIDCPasswordGrantAccessTokenProviderConfig {
	return clientauth.OIDCPasswordGrantAccessTokenProviderConfig{
		ProviderURL:  c.ProviderURL,
		TokenURL:     c.TokenURL,
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		Username:     c.Username,
		Password:     c.Password,
		Scopes:       c.Scopes,

		TokenExpiryLeeway:       c.TokenExpiryLeeway,
		RetryMaxAttempts:        c.RetryMaxAttempts,
		RetryInitialInterval:    c.RetryInitialInterval,
		RetryMaxInterval:        c.RetryMaxInterval,
		RetryBackoffCoefficient: c.RetryBackoffCoefficient,
	}
}

func (c ConfigOIDC) adGrantConfig() clientauth.OIDCCustomGrantAccessTokenProviderConfig {
	return clientauth.OIDCCustomGrantAccessTokenProviderConfig{
		ProviderURL:  c.ProviderURL,
		TokenURL:     c.TokenURL,
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		AuthStyle:    oauth2.AuthStyleInHeader,
		Scopes:       c.Scopes,
		Audience:     c.Audience,
		GrantType:    "ad",
		EndpointParams: url.Values{
			"username": []string{c.Username},
			"password": []string{c.Password},
		},

		TokenExpiryLeeway:       c.TokenExpiryLeeway,
		RetryMaxAttempts:        c.RetryMaxAttempts,
		RetryInitialInterval:    c.RetryInitialInterval,
		RetryMaxInterval:        c.RetryMaxInterval,
		RetryBackoffCoefficient: c.RetryBackoffCoefficient,
	}
}

func (c ConfigOIDC) TokenProvider(ctx context.Context) (clientauth.AccessTokenProvider, error) {
	if !c.Enabled {
		return nil, nil
	}

	// Default to "password" grant type.
	if c.GrantType == "" {
		c.GrantType = "password"
	}

	switch c.GrantType {
	case "password":
		return c.passwordTokenProvider(ctx)
	case "ad":
		return c.adTokenProvider(ctx)
	default:
		return nil, fmt.Errorf("OIDC GrantType: invalid value %q", c.GrantType)
	}
}

func (c ConfigOIDC) passwordTokenProvider(ctx context.Context) (clientauth.AccessTokenProvider, error) {
	//nolint:staticcheck // ACTApro DEV requires the legacy token provider.
	return clientauth.NewOIDCPasswordGrantAccessTokenProvider(ctx, c.passwordGrantConfig())
}

func (c ConfigOIDC) adTokenProvider(ctx context.Context) (clientauth.AccessTokenProvider, error) {
	return clientauth.NewOIDCCustomGrantAccessTokenProvider(ctx, c.adGrantConfig())
}
