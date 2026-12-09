package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"

	"pos/api/internal/config"
	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/iam/internal/dto"
	"pos/api/modules/iam/internal/models"
	"pos/api/modules/iam/internal/repositories"
	orgc "pos/api/modules/org/contract"
)

const bcryptCost = 12

// reuseGrace is how long a just-rotated refresh token is still accepted.
const reuseGrace = 30 * time.Second

type Service struct {
	db       *database.DB
	repo     *repositories.Repositories
	audit    *audit.Recorder
	tokens   *auth.Tokens
	perms    *auth.Catalog
	cfg      config.Config
	branches orgc.Reader
	dummy    []byte // hash compared when a username doesn't exist, so timing doesn't reveal it
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, t *auth.Tokens, p *auth.Catalog, cfg config.Config, b orgc.Reader) *Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcryptCost)
	return &Service{db: db, repo: repo, audit: a, tokens: t, perms: p, cfg: cfg, branches: b, dummy: dummy}
}

func now() time.Time { return time.Now().UTC() }

func hashSecret(s string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(s), bcryptCost)
	return string(h), err
}

func newOpaqueToken() (token, hash string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, tokenHash(token)
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func hexIDs(ids []bson.ObjectID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.Hex()
	}
	return out
}

// principal builds the token claims from the user's current role.
func (s *Service) principal(ctx context.Context, u models.User) (auth.Principal, error) {
	role, err := s.repo.Roles.ByID(ctx, u.RoleID)
	if err != nil {
		return auth.Principal{}, err
	}
	return auth.Principal{UserID: u.ID.Hex(), Username: u.Username, Name: u.Name, RoleID: u.RoleID.Hex(),
		Permissions: role.Permissions, AllBranches: u.AllBranches, BranchIDs: hexIDs(u.BranchIDs)}, nil
}

// session issues a new access token and a refresh token in the given family.
func (s *Service) session(ctx context.Context, u models.User, family, userAgent string) (dto.Session, string, error) {
	p, err := s.principal(ctx, u)
	if err != nil {
		return dto.Session{}, "", err
	}
	access, exp, err := s.tokens.Issue(p)
	if err != nil {
		return dto.Session{}, "", err
	}
	refresh, hash := newOpaqueToken()
	t := now()
	if family == "" {
		family, _ = newOpaqueToken()
	}
	if err := s.repo.Tokens.Insert(ctx, models.RefreshToken{ID: hash, UserID: u.ID, FamilyID: family,
		ExpiresAt: t.Add(s.cfg.RefreshTTL), CreatedAt: t, UserAgent: userAgent}); err != nil {
		return dto.Session{}, "", err
	}
	return dto.Session{AccessToken: access, ExpiresAt: exp, User: dto.NewUserResponse(u), Principal: p}, refresh, nil
}

func (s *Service) activeUser(ctx context.Context, id bson.ObjectID) (models.User, error) {
	u, err := s.repo.Users.ByID(ctx, id)
	if err != nil || u.Status != models.StatusActive {
		return u, apperror.New(apperror.KindUnauthorized, "SESSION_ENDED", "Your session has ended. Sign in again.")
	}
	return u, nil
}

var errBadLogin = apperror.New(apperror.KindUnauthorized, "INVALID_CREDENTIALS", "Username or password is incorrect.")

func (s *Service) Login(ctx context.Context, in dto.Login, userAgent string) (dto.Session, string, error) {
	u, err := s.repo.Users.Get(ctx, bson.M{"username": normalizeUsername(in.Username)})
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummy, []byte(in.Password))
		if database.IsNotFound(err) {
			return dto.Session{}, "", errBadLogin
		}
		return dto.Session{}, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil || u.Status != models.StatusActive {
		return dto.Session{}, "", errBadLogin
	}
	sess, refresh, err := s.session(ctx, u, "", userAgent)
	if err != nil {
		return sess, "", err
	}
	_ = s.repo.SetLastLogin(ctx, u.ID, now())
	return sess, refresh, s.audit.Record(auth.WithPrincipal(ctx, sess.Principal), "iam.auth.login", "user", u.ID.Hex(), nil, nil)
}

// Refresh rotates the refresh token. Presenting an already-used token revokes the whole
// family, because it means the token was copied.
func (s *Service) Refresh(ctx context.Context, token, userAgent string) (dto.Session, string, error) {
	ended := apperror.New(apperror.KindUnauthorized, "SESSION_ENDED", "Your session has ended. Sign in again.")
	if token == "" {
		return dto.Session{}, "", ended
	}
	t := now()
	rt, err := s.repo.UseToken(ctx, tokenHash(token), t)
	if database.IsNotFound(err) {
		old, gerr := s.repo.Tokens.Get(ctx, bson.M{"_id": tokenHash(token)})
		if gerr != nil {
			return dto.Session{}, "", ended
		}
		// A reuse right after rotation is almost always a lost response (page reload, dropped
		// connection), not theft: continue the family instead of ending it.
		if old.RevokedAt == nil && old.UsedAt != nil && t.Sub(*old.UsedAt) < reuseGrace {
			rt, err = old, nil
		} else {
			_ = s.repo.RevokeFamily(ctx, old.FamilyID, t)
			return dto.Session{}, "", ended
		}
	}
	if err != nil {
		return dto.Session{}, "", err
	}
	if t.After(rt.ExpiresAt) {
		return dto.Session{}, "", ended
	}
	u, err := s.activeUser(ctx, rt.UserID)
	if err != nil {
		return dto.Session{}, "", err
	}
	return s.session(ctx, u, rt.FamilyID, userAgent)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	rt, err := s.repo.Tokens.Get(ctx, bson.M{"_id": tokenHash(token)})
	if database.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.repo.RevokeFamily(ctx, rt.FamilyID, now())
}

// Me returns the caller with permissions read fresh from the database.
func (s *Service) Me(ctx context.Context) (dto.Session, error) {
	p, _ := auth.FromContext(ctx)
	id, _ := bson.ObjectIDFromHex(p.UserID)
	u, err := s.activeUser(ctx, id)
	if err != nil {
		return dto.Session{}, err
	}
	fresh, err := s.principal(ctx, u)
	return dto.Session{User: dto.NewUserResponse(u), Principal: fresh}, err
}

func (s *Service) ChangePassword(ctx context.Context, in dto.ChangePassword) error {
	p, _ := auth.FromContext(ctx)
	id, _ := bson.ObjectIDFromHex(p.UserID)
	u, err := s.activeUser(ctx, id)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Current)) != nil {
		return apperror.Field("current_password", "Current password is incorrect.")
	}
	h, err := hashSecret(in.New)
	if err != nil {
		return err
	}
	return s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetField(ctx, u.ID, "password_hash", h, now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, "iam.user.change_password", "user", u.ID.Hex(), nil, nil)
	})
}
