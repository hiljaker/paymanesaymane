package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/mailer"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/password"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/securetoken"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 128
	maxEmailLength    = 254
	resetTokenTTL     = 30 * time.Minute
	envDevelopment    = "development"
)

var dummyPasswordHash = sync.OnceValues(func() (string, error) {
	return password.Hash("dummy-password-untuk-timing-123")
})

type User struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
}

type Principal struct {
	User      User
	SessionID uuid.UUID
}

type LoginResult struct {
	User      User
	SessionID uuid.UUID
	Token     string
	ExpiresAt time.Time
}

type AuthService struct {
	store      *repository.Store
	secret     []byte
	sessionTTL time.Duration
	appBaseURL string
	env        string
	notifier   mailer.Sender
	now        func() time.Time
	resetTTL   time.Duration
}

func NewAuthService(
	store *repository.Store,
	secret []byte,
	sessionTTL time.Duration,
	appBaseURL string,
	env string,
	notifier mailer.Sender,
) *AuthService {
	return &AuthService{
		store:      store,
		secret:     secret,
		sessionTTL: sessionTTL,
		appBaseURL: strings.TrimRight(appBaseURL, "/"),
		env:        env,
		notifier:   notifier,
		now:        func() time.Time { return time.Now().UTC() },
		resetTTL:   resetTokenTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, rawEmail, plainPassword string) (User, error) {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return User{}, err
	}
	if err := validatePassword(plainPassword); err != nil {
		return User{}, err
	}
	hash, err := password.Hash(plainPassword)
	if err != nil {
		return User{}, apperror.Internal(fmt.Errorf("hash password: %w", err))
	}
	now := s.now().UTC()
	id := uuid.New()
	if err := s.store.CreateUser(ctx, id, email, hash, now); err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			return User{}, apperror.Conflict("EMAIL_TAKEN", "Email sudah terdaftar.")
		}
		return User{}, apperror.Internal(err)
	}
	return User{ID: id, Email: email, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *AuthService) Login(ctx context.Context, rawEmail, plainPassword string) (LoginResult, error) {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return LoginResult{}, apperror.Unauthorized("Email atau kata sandi salah.")
	}
	record, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.verifyDummy(plainPassword)
			return LoginResult{}, apperror.Unauthorized("Email atau kata sandi salah.")
		}
		return LoginResult{}, apperror.Internal(err)
	}
	ok, err := password.Verify(plainPassword, record.PasswordHash)
	if err != nil || !ok {
		return LoginResult{}, apperror.Unauthorized("Email atau kata sandi salah.")
	}

	token, err := securetoken.Generate()
	if err != nil {
		return LoginResult{}, apperror.Internal(err)
	}
	now := s.now().UTC()
	expiresAt := now.Add(s.sessionTTL)
	sessionID := uuid.New()
	if err := s.store.CreateSession(ctx, repository.SessionRecord{
		ID:        sessionID,
		UserID:    record.ID,
		TokenHash: securetoken.Hash(s.secret, token),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}); err != nil {
		return LoginResult{}, apperror.Internal(fmt.Errorf("create session: %w", err))
	}

	return LoginResult{
		User:      userFromRecord(record),
		SessionID: sessionID,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (Principal, error) {
	if strings.TrimSpace(token) == "" {
		return Principal{}, apperror.Unauthorized("Sesi tidak ditemukan.")
	}
	session, err := s.store.GetSessionByTokenHash(ctx, securetoken.Hash(s.secret, token))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return Principal{}, apperror.Unauthorized("Sesi tidak valid.")
		}
		return Principal{}, apperror.Internal(err)
	}
	now := s.now().UTC()
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return Principal{}, apperror.Unauthorized("Sesi sudah berakhir.")
	}
	record, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return Principal{}, apperror.Unauthorized("Sesi tidak valid.")
		}
		return Principal{}, apperror.Internal(err)
	}
	return Principal{User: userFromRecord(record), SessionID: session.ID}, nil
}

func (s *AuthService) Logout(ctx context.Context, sessionID uuid.UUID) error {
	if err := s.store.RevokeSessionByID(ctx, sessionID, s.now().UTC()); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *AuthService) ChangePassword(
	ctx context.Context,
	userID, sessionID uuid.UUID,
	currentPassword, newPassword string,
) error {
	record, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.Unauthorized("Sesi tidak valid.")
		}
		return apperror.Internal(err)
	}
	ok, err := password.Verify(currentPassword, record.PasswordHash)
	if err != nil || !ok {
		return apperror.BadRequest("INVALID_CURRENT_PASSWORD", "Kata sandi saat ini salah.")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if currentPassword == newPassword {
		return apperror.BadRequest("PASSWORD_REUSE", "Kata sandi baru harus berbeda dari kata sandi saat ini.")
	}
	newHash, err := password.Hash(newPassword)
	if err != nil {
		return apperror.Internal(fmt.Errorf("hash password: %w", err))
	}
	now := s.now().UTC()
	if err := s.store.InTx(ctx, func(tx *repository.Store) error {
		if err := tx.UpdateUserPassword(ctx, userID, newHash, now); err != nil {
			return err
		}
		return tx.RevokeUserSessionsExcept(ctx, userID, sessionID, now)
	}); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, rawEmail string) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	record, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return apperror.Internal(err)
	}

	token, err := securetoken.Generate()
	if err != nil {
		return apperror.Internal(err)
	}
	now := s.now().UTC()
	resetRecord := repository.PasswordResetRecord{
		ID:        uuid.New(),
		UserID:    record.ID,
		TokenHash: securetoken.Hash(s.secret, token),
		ExpiresAt: now.Add(s.resetTTL),
		CreatedAt: now,
	}
	if err := s.store.InTx(ctx, func(tx *repository.Store) error {
		if err := tx.InvalidateUserResetTokens(ctx, record.ID, now); err != nil {
			return err
		}
		return tx.CreatePasswordResetToken(ctx, resetRecord)
	}); err != nil {
		return apperror.Internal(err)
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.appBaseURL, url.QueryEscape(token))
	if s.notifier != nil {
		if err := s.notifier.SendPasswordReset(ctx, mailer.PasswordReset{
			To:       record.Email,
			ResetURL: resetURL,
		}); err != nil {
			slog.Error("gagal mengirim email reset password", "error", err)
		}
		return nil
	}
	if s.env == envDevelopment {
		slog.Info("tautan reset password (development)", "url", resetURL)
	}
	return nil
}

func (s *AuthService) ConfirmPasswordReset(ctx context.Context, token, newPassword string) error {
	if strings.TrimSpace(token) == "" {
		return apperror.BadRequest("INVALID_RESET_TOKEN", "Tautan reset tidak valid atau kedaluwarsa.")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	record, err := s.store.GetPasswordResetTokenByHash(ctx, securetoken.Hash(s.secret, token))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.BadRequest("INVALID_RESET_TOKEN", "Tautan reset tidak valid atau kedaluwarsa.")
		}
		return apperror.Internal(err)
	}
	now := s.now().UTC()
	if record.UsedAt != nil || !now.Before(record.ExpiresAt) {
		return apperror.BadRequest("INVALID_RESET_TOKEN", "Tautan reset tidak valid atau kedaluwarsa.")
	}

	newHash, err := password.Hash(newPassword)
	if err != nil {
		return apperror.Internal(fmt.Errorf("hash password: %w", err))
	}
	if err := s.store.InTx(ctx, func(tx *repository.Store) error {
		if err := tx.UpdateUserPassword(ctx, record.UserID, newHash, now); err != nil {
			return err
		}
		if err := tx.MarkPasswordResetTokenUsed(ctx, record.ID, now); err != nil {
			return err
		}
		return tx.RevokeAllUserSessions(ctx, record.UserID, now)
	}); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.BadRequest("INVALID_RESET_TOKEN", "Tautan reset tidak valid atau kedaluwarsa.")
		}
		return apperror.Internal(err)
	}
	return nil
}

func (s *AuthService) verifyDummy(plain string) {
	hash, err := dummyPasswordHash()
	if err != nil {
		return
	}
	_, _ = password.Verify(plain, hash)
}

func normalizeEmail(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" || len(trimmed) > maxEmailLength {
		return "", apperror.BadRequest("INVALID_EMAIL", "Format email tidak valid.")
	}
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || parsed.Address != trimmed {
		return "", apperror.BadRequest("INVALID_EMAIL", "Format email tidak valid.")
	}
	return trimmed, nil
}

func validatePassword(plain string) error {
	length := utf8.RuneCountInString(plain)
	if length < minPasswordLength || length > maxPasswordLength {
		return apperror.BadRequest(
			"INVALID_PASSWORD",
			fmt.Sprintf("Kata sandi harus %d-%d karakter.", minPasswordLength, maxPasswordLength),
		)
	}
	hasLetter := false
	hasDigit := false
	for _, r := range plain {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return apperror.BadRequest("INVALID_PASSWORD", "Kata sandi harus memuat huruf dan angka.")
	}
	return nil
}

func userFromRecord(record repository.UserRecord) User {
	return User{
		ID:        record.ID,
		Email:     record.Email,
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}
}
