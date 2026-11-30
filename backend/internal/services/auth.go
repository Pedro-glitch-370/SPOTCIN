package services

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"SPOTCIN/backend/internal/models"
)

// Esse service é pra registro, login e validação de token

var ErrInvalidCredentials = errors.New("credenciais inválidas")
var ErrEmailTaken = errors.New("email já cadastrado")

func jwtSecret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = "dev-secret-change-me"
	}
	return []byte(s)
}

// Cria um usuário com uma senha hasheada
func RegisterUser(db *gorm.DB, email, password string) (*models.User, error) {
	var existing models.User
	if err := db.Where("email = ?", email).First(&existing).Error; err == nil { // consulta o postgre pelo email
		return nil, ErrEmailTaken // se já existe, cai aqui
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) // gera a senha encriptada
	if err != nil {
		return nil, err
	}

	// cria user com UUID v4, email e hash da senha
	user := &models.User{
		ID:       uuid.NewString(),
		Email:    email,
		Password: string(hash), // vai ser omitido no json
	}
	if err := db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// Valida as credenciais e emite um JWT de 24h
func LoginUser(db *gorm.DB, email, password string) (string, *models.User, error) {
	var user models.User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil { // consulta o postgre pelo email
		return "", nil, ErrInvalidCredentials // se não existe, cai aqui
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil { // compara as senhas pelo hash
		return "", nil, ErrInvalidCredentials // se falhar, cai aqui
	}
	
	// cria o token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString(jwtSecret()) // assinatura
	if err != nil {
		return "", nil, err
	}
	return signed, &user, nil // retorna o token assinado
}

// Valida um JWT e tira dele o user_id (sub)
func ParseToken(tokenString string) (string, error) {
	// o Paser lê, decodifica, checa a assinatura e valida as claims (sub e exp)
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inválido")
		}
		return jwtSecret(), nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("token inválido")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("claims inválidas")
	}
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", errors.New("sub ausente")
	}
	return sub, nil // retorna o id do user
}