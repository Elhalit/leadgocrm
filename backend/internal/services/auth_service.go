package services

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "leadgo/backend/internal/models"
    "leadgo/backend/internal/repository"
)

// JWTClaims represents the custom claims stored in JWTs.
type JWTClaims struct {
    UserID   uint   `json:"user_id"`
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

// AuthService handles authentication and token generation/validation.
type AuthService struct {
    userRepo   *repository.UserRepository
    jwtSecret  []byte
    tokenTTL   time.Duration
}

// NewAuthService constructs a new AuthService. jwtSecret must be provided.
func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
    ttl := 24 * time.Hour
    return &AuthService{userRepo: userRepo, jwtSecret: []byte(jwtSecret), tokenTTL: ttl}
}

// RegisterUser creates a new user with a hashed password.
func (a *AuthService) RegisterUser(username, password, role string) (*models.User, error) {
    // Hash password
    hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }
    user := &models.User{Username: username, PasswordHash: string(hashed), Role: role}
    return a.userRepo.Create(user)
}

// Authenticate checks username and password and returns the user if valid.
func (a *AuthService) Authenticate(username, password string) (*models.User, error) {
    user, err := a.userRepo.FindByUsername(username)
    if err != nil {
        return nil, err
    }
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return nil, errors.New("invalid credentials")
    }
    return user, nil
}

// GenerateToken generates a signed JWT for the given user.
func (a *AuthService) GenerateToken(u *models.User) (string, error) {
    now := time.Now()
    claims := JWTClaims{
        UserID:   u.ID,
        Username: u.Username,
        Role:     u.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(a.tokenTTL)),
            Subject:   u.Username,
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(a.jwtSecret)
}

// ParseToken validates a token and returns its claims.
func (a *AuthService) ParseToken(tokenStr string) (*JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
        return a.jwtSecret, nil
    })
    if err != nil {
        return nil, err
    }
    if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
        return claims, nil
    }
    return nil, errors.New("invalid token")
}
