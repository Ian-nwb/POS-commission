// Package auth holds the authenticated principal, access tokens and the permission catalog.
// It has no HTTP dependencies so services can use it.
package auth

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AllPermissions is granted to the Owner role.
const AllPermissions = "*"

type Principal struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Name        string   `json:"name"`
	RoleID      string   `json:"role_id"`
	Permissions []string `json:"permissions"`
	AllBranches bool     `json:"all_branches"`
	BranchIDs   []string `json:"branch_ids"`
}

func (p Principal) Has(perm string) bool {
	for _, g := range p.Permissions {
		if g == AllPermissions || g == perm {
			return true
		}
	}
	return false
}

func (p Principal) CanAccessBranch(id string) bool {
	return p.AllBranches || slices.Contains(p.BranchIDs, id)
}

type ctxKey int

const (
	principalKey ctxKey = iota
	branchKey
)

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

func WithBranch(ctx context.Context, branchID string) context.Context {
	return context.WithValue(ctx, branchKey, branchID)
}

// BranchFrom returns the branch the request is scoped to ("" when not branch-scoped).
func BranchFrom(ctx context.Context) string {
	b, _ := ctx.Value(branchKey).(string)
	return b
}

// Tokens issues and verifies short-lived HS256 access tokens.
type Tokens struct {
	secret []byte
	ttl    time.Duration
}

func NewTokens(secret []byte, ttl time.Duration) *Tokens { return &Tokens{secret: secret, ttl: ttl} }

type claims struct {
	jwt.RegisteredClaims
	Principal
}

func (t *Tokens) Issue(p Principal) (string, time.Time, error) {
	exp := time.Now().Add(t.ttl)
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: p.UserID, ExpiresAt: jwt.NewNumericDate(exp), IssuedAt: jwt.NewNumericDate(time.Now())},
		Principal:        p,
	})
	s, err := tok.SignedString(t.secret)
	return s, exp, err
}

func (t *Tokens) Parse(token string) (Principal, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}), jwt.WithExpirationRequired())
	if err != nil {
		return Principal{}, err
	}
	if c.UserID == "" {
		return Principal{}, errors.New("token has no subject")
	}
	return c.Principal, nil
}

// Permission is one grantable action, declared by the module that owns it.
type Permission struct {
	Key    string `json:"key"`
	Module string `json:"module"`
	Label  string `json:"label"`
}

// Catalog collects permissions declared by enabled modules.
type Catalog struct {
	mu    sync.RWMutex
	perms map[string]Permission
}

func NewCatalog() *Catalog { return &Catalog{perms: map[string]Permission{}} }

func (c *Catalog) Add(module string, perms map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, label := range perms {
		if !strings.HasPrefix(k, module+".") {
			panic("permission " + k + " must start with " + module + ".")
		}
		c.perms[k] = Permission{Key: k, Module: module, Label: label}
	}
}

func (c *Catalog) Known(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.perms[key]
	return ok || key == AllPermissions
}

func (c *Catalog) List() []Permission {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Permission, 0, len(c.perms))
	for _, p := range c.perms {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
