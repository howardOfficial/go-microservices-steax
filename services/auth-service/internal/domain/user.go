package domain

import (
	"context"
	"errors"
	"time"
)

// Роли пользователей платформы Steax.
const (
	RolePlayer    = "player"
	RoleDeveloper = "developer"
	RoleModerator = "moderator"
)

// Sentinel-ошибки слоёв repository и usecase.
var (
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailExists   = errors.New("email already registered")
	ErrUsernameTaken = errors.New("username already taken")
	ErrInvalidCreds  = errors.New("invalid credentials")
)

// ValidationError сигнализирует о некорректном вводе клиента (HTTP 400).
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// User — базовая сущность аккаунта. PasswordHash никогда не сериализуется.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest — payload POST /register.
// Role необязателен: player или developer; moderator назначается администратором.
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// LoginRequest — payload POST /login. Идентификатор — username или email.
type LoginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse возвращается при успешной аутентификации.
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UserRepository абстрагирует персистентность аккаунтов.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
}

// AuthUsecase описывает бизнес-логику аккаунтов.
type AuthUsecase interface {
	Register(ctx context.Context, req RegisterRequest) (*User, error)
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	GetProfile(ctx context.Context, userID string) (*User, error)
}
