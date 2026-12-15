package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/steax/auth-service/internal/domain"
)

// AuthUsecase реализует domain.AuthUsecase.
type AuthUsecase struct {
	users         domain.UserRepository
	jwtSecret     []byte
	jwtExpiration time.Duration
}

// NewAuthUsecase собирает usecase с его зависимостями.
func NewAuthUsecase(users domain.UserRepository, jwtSecret string, jwtExpiration time.Duration) *AuthUsecase {
	return &AuthUsecase{users: users, jwtSecret: []byte(jwtSecret), jwtExpiration: jwtExpiration}
}

// Register валидирует ввод, хэширует пароль и сохраняет аккаунт с ролью.
func (u *AuthUsecase) Register(ctx context.Context, req domain.RegisterRequest) (*domain.User, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))

	if len(req.Username) < 3 {
		return nil, &domain.ValidationError{Message: "username must be at least 3 characters"}
	}
	if !strings.Contains(req.Email, "@") || len(req.Email) < 5 {
		return nil, &domain.ValidationError{Message: "a valid email is required"}
	}
	if len(req.Password) < 6 {
		return nil, &domain.ValidationError{Message: "password must be at least 6 characters"}
	}
	// Роль назначается здесь: по умолчанию игрок, разработчик — по явному
	// запросу; роль модератора выдаётся администратором в обход регистрации.
	switch req.Role {
	case "", domain.RolePlayer:
		req.Role = domain.RolePlayer
	case domain.RoleDeveloper:
		req.Role = domain.RoleDeveloper
	default:
		return nil, &domain.ValidationError{Message: "role must be player or developer"}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Username:     req.Username,
		Email:        req.Email,
		Role:         req.Role,
		PasswordHash: string(hash),
	}
	if err := u.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login сверяет пароль по username или email и выдаёт JWT с claim'ом role.
func (u *AuthUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	identifier := strings.TrimSpace(req.Username)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Email)
	}
	if identifier == "" || req.Password == "" {
		return nil, &domain.ValidationError{Message: "username/email and password are required"}
	}

	user, err := u.users.GetByUsername(ctx, identifier)
	if errors.Is(err, domain.ErrUserNotFound) {
		user, err = u.users.GetByEmail(ctx, strings.ToLower(identifier))
	}
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCreds
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCreds
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, err
	}
	return &domain.LoginResponse{Token: token, User: *user}, nil
}

// GetProfile возвращает аккаунт для аутентифицированного пользователя.
func (u *AuthUsecase) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.users.GetByID(ctx, userID)
}

func (u *AuthUsecase) generateToken(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":      user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(u.jwtExpiration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(u.jwtSecret)
}
