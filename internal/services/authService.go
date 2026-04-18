package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"assignment3/internal/models"
	"assignment3/internal/store"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo   *store.UserRepository
	jwtSecret  []byte
	tokenTTL   time.Duration
	issuerName string
}

func NewAuthService(userRepo *store.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtSecret:  []byte(jwtSecret),
		tokenTTL:   24 * time.Hour,
		issuerName: "epl-hub",
	}
}

type AuthClaims struct {
	UserID int         `json:"user_id"`
	Role   models.Role `json:"role"`
	jwt.RegisteredClaims
}

type RegisterInput struct {
	Email       string      `json:"email"`
	DisplayName string      `json:"display_name"`
	Password    string      `json:"password"`
	Role        models.Role `json:"role,omitempty"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *AuthService) Register(input *RegisterInput) (*models.User, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}
	if len(input.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	role := s.detectRoleFromEmail(email)

	if existing, _ := s.userRepo.GetByEmail(email); existing != nil {
		return nil, errors.New("user with this email already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	verificationCode, err := generateNumericCode(6)
	if err != nil {
		return nil, err
	}

	emailVerified := false
	if os.Getenv("SMTP_DEBUG") == "true" {
		emailVerified = true
	}

	user := &models.User{
		Email:           email,
		DisplayName:     strings.TrimSpace(input.DisplayName),
		Role:            role,
		EmailVerified:   emailVerified,
		HashedPassword:  string(hashed),
		VerificationKey: verificationCode,
	}

	created, err := s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	s.sendVerificationEmail(created.Email, verificationCode)

	created.HashedPassword = ""
	created.VerificationKey = ""

	return created, nil
}

func (s *AuthService) VerifyCode(email, code string) (*models.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	code = strings.TrimSpace(code)
	if email == "" || code == "" {
		return nil, errors.New("email and code are required")
	}

	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.VerificationKey == "" || user.VerificationKey != code {
		return nil, errors.New("invalid verification code")
	}

	user.EmailVerified = true
	user.VerificationKey = ""

	updated, err := s.userRepo.Update(user)
	if err != nil {
		return nil, err
	}

	updated.HashedPassword = ""
	return updated, nil
}

func (s *AuthService) Login(input *LoginInput) (string, *models.User, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" {
		return "", nil, errors.New("email cannot be empty")
	}

	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	if !user.EmailVerified {
		return "", nil, errors.New("email is not verified")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(input.Password)); err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	token, err := s.generateJWT(user)
	if err != nil {
		return "", nil, err
	}

	user.HashedPassword = ""
	user.VerificationKey = ""
	return token, user, nil
}

func (s *AuthService) ParseToken(tokenStr string) (*AuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &AuthClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AuthClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *AuthService) generateJWT(user *models.User) (string, error) {
	now := time.Now()
	claims := AuthClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuerName,
			Subject:   string(rune(user.ID)),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func generateRandomKey(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func generateNumericCode(length int) (string, error) {
	const digits = "0123456789"
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = digits[int(b[i])%len(digits)]
	}
	return string(b), nil
}

func (s *AuthService) sendVerificationEmail(toEmail, code string) {
	if os.Getenv("SMTP_DEBUG") == "true" {
		log.Printf("DEBUG: Verification code for %s: %s (SMTP_DEBUG=true)", toEmail, code)
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
		return
	}

	mailerPath := filepath.Join(wd, "scripts", "mailer.js")
	cmd := exec.Command("node", mailerPath, code, toEmail)

	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Node.js mailer failed: %v, output: %s", err, string(output))
		log.Printf("FALLBACK DEBUG: Verification code for %s: %s", toEmail, code)
	} else {
		log.Printf("Node.js mailer success: %s", string(output))
	}
}

func (s *AuthService) sendVerificationEmails(toEmails []string, code string) {
	if len(toEmails) == 0 {
		log.Printf("No emails provided for verification")
		return
	}

	if os.Getenv("SMTP_DEBUG") == "true" {
		for _, email := range toEmails {
			log.Printf("DEBUG: Verification code for %s: %s (SMTP_DEBUG=true)", email, code)
		}
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
		return
	}

	mailerPath := filepath.Join(wd, "scripts", "mailer.js")

	emailsJSON, err := json.Marshal(toEmails)
	if err != nil {
		log.Printf("Failed to marshal emails to JSON: %v", err)
		return
	}

	cmd := exec.Command("node", mailerPath, code, string(emailsJSON))

	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Node.js mailer failed: %v, output: %s", err, string(output))
		for _, email := range toEmails {
			log.Printf("FALLBACK DEBUG: Verification code for %s: %s", email, code)
		}
	} else {
		log.Printf("Node.js mailer success: %s", string(output))
	}
}

func (s *AuthService) detectRoleFromEmail(email string) models.Role {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return models.RoleUser
	}
	localPart := strings.ToLower(parts[0])
	domainPart := strings.ToLower(parts[1])

	log.Printf("[Auth] Detecting role for email: %s", email)

	if domainPart != "epl-hub.com" {
		return models.RoleUser
	}

	// Pattern: [role]-[HHMM]
	localPart = strings.TrimPrefix(localPart, "email_")

	now := time.Now()
	for i := -2; i <= 2; i++ {
		checkTime := now.Add(time.Duration(i) * time.Minute)
		expectedSuffix := "-" + checkTime.Format("1504")

		if strings.HasSuffix(localPart, expectedSuffix) {
			rolePart := strings.TrimSuffix(localPart, expectedSuffix)
			log.Printf("[Auth] Magic suffix matched (%s). Role part: %s", expectedSuffix, rolePart)

			switch rolePart {
			case "admin":
				log.Printf("[Auth] Assigned role: models.RoleAdmin")
				return models.RoleAdmin
			case "editor":
				log.Printf("[Auth] Assigned role: models.RoleEditor")
				return models.RoleEditor
			case "moderator":
				log.Printf("[Auth] Assigned role: models.RoleModerator")
				return models.RoleModerator
			case "commentator":
				log.Printf("[Auth] Assigned role: models.RoleCommentator")
				return models.RoleCommentator
			}
		}
	}

	log.Printf("[Auth] No magic pattern matched on epl-hub.com. Defaulting to: models.RoleUser")
	return models.RoleUser
}

func (s *AuthService) generateRoleHash(role string) string {
	secret := os.Getenv("ROLE_SECRET")
	if secret == "" {
		secret = "default-magic-secret"
	}
	hash := sha256.Sum256([]byte(role + secret))
	return hex.EncodeToString(hash[:6])
}
