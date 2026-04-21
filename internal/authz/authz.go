// Package authz implements the Heimdal authentication (OIDC) and
// authorization (Casbin) primitives used by all services that face users
// or other services.
//
// At a high level:
//
//   - OIDC is used for user authentication via Zitadel/Keycloak.
//   - Every API request carries an access token that is verified against
//     the OIDC provider's JWKS endpoint.
//   - Casbin evaluates (subject, tenant, resource, action) tuples using a
//     RBAC-with-domains model (each tenant is a "domain").
package authz

import (
	"context"
	"errors"
	"fmt"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/coreos/go-oidc/v3/oidc"
)

// CasbinModel is a domain-scoped RBAC model. Each tenant is a domain,
// letting us grant a role within a specific tenant.
const CasbinModel = `
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act

[role_definition]
g = _, _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch(r.obj, p.obj) && regexMatch(r.act, p.act)
`

// OIDCConfig holds OIDC settings.
type OIDCConfig struct {
	IssuerURL string // e.g., http://zitadel:8080
	ClientID  string
	Audience  string
}

// Verifier holds an OIDC IDToken verifier.
type Verifier struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
}

// NewVerifier builds an OIDC verifier. The provider's discovery endpoint
// is fetched at startup.
func NewVerifier(ctx context.Context, cfg OIDCConfig) (*Verifier, error) {
	if cfg.IssuerURL == "" {
		return nil, errors.New("authz: OIDC IssuerURL is required")
	}
	provider, err := oidc.NewProvider(ctx, cfg.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	verifier := provider.Verifier(&oidc.Config{
		ClientID: cfg.ClientID,
	})
	return &Verifier{provider: provider, verifier: verifier}, nil
}

// Claims is the minimal set of claims Heimdal consumes.
type Claims struct {
	Subject  string   `json:"sub"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
	TenantID string   `json:"tenant_id"`
	Roles    []string `json:"roles"`
}

// VerifyIDToken validates an ID token and extracts Heimdal claims.
func (v *Verifier) VerifyIDToken(ctx context.Context, rawIDToken string) (*Claims, error) {
	if v == nil || v.verifier == nil {
		return nil, errors.New("authz: verifier not initialized")
	}
	tok, err := v.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify id token: %w", err)
	}
	var c Claims
	if err := tok.Claims(&c); err != nil {
		return nil, fmt.Errorf("extract claims: %w", err)
	}
	return &c, nil
}

// NewEnforcer builds a Casbin enforcer with the domain-scoped RBAC model.
// Policies are loaded from the provided adapter (e.g., gorm-adapter-v3
// connected to Postgres).
func NewEnforcer(adapter persist.Adapter) (*casbin.Enforcer, error) {
	m, err := model.NewModelFromString(CasbinModel)
	if err != nil {
		return nil, fmt.Errorf("casbin model: %w", err)
	}
	e, err := casbin.NewEnforcer(m, adapter)
	if err != nil {
		return nil, fmt.Errorf("casbin enforcer: %w", err)
	}
	if err := e.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("casbin load policy: %w", err)
	}
	return e, nil
}

// Can reports whether the subject is allowed to perform action on obj
// within the given tenant.
func Can(e *casbin.Enforcer, sub, tenant, obj, action string) (bool, error) {
	if e == nil {
		return false, errors.New("authz: enforcer not initialized")
	}
	return e.Enforce(sub, tenant, obj, action)
}
