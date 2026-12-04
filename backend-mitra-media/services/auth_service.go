package services

import (
	"backend-mitra-media/config"
	"backend-mitra-media/models"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/iterator"
)

type AuthClaims struct {
	UserID         string          `json:"userId"`
	Username       string          `json:"username"`
	FullName       string          `json:"fullName"`
	Role           models.UserRole `json:"role"`
	TechnicianTeam string          `json:"technicianTeam,omitempty"`
	ExpiresAt      int64           `json:"exp"`
}

type AuthService struct {
	secretKey []byte
	tokenTTL  time.Duration
}

func NewAuthService() *AuthService {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("ADMIN_API_KEY"))
	}
	if secret == "" {
		secret = "dev-local-only-key-32chars!"
	}

	return &AuthService{
		secretKey: []byte(secret),
		tokenTTL:  24 * time.Hour,
	}
}

func (s *AuthService) GenerateToken(user *models.User) (string, error) {
	claims := AuthClaims{
		UserID:         user.ID,
		Username:       user.Username,
		FullName:       user.FullName,
		Role:           user.Role,
		TechnicianTeam: user.TechnicianTeam,
		ExpiresAt:      time.Now().Add(s.tokenTTL).Unix(),
	}

	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	mac := hmac.New(sha256.New, s.secretKey)
	_, _ = mac.Write([]byte(encodedPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return encodedPayload + "." + signature, nil
}

func (s *AuthService) VerifyToken(token string) (*AuthClaims, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 {
		return nil, errors.New("format token tidak valid")
	}

	encodedPayload, encodedSig := parts[0], parts[1]
	mac := hmac.New(sha256.New, s.secretKey)
	_, _ = mac.Write([]byte(encodedPayload))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(encodedSig)
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return nil, errors.New("tanda tangan token tidak valid")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return nil, errors.New("payload token rusak")
	}

	var claims AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("gagal membaca klaim token")
	}

	if time.Now().Unix() > claims.ExpiresAt {
		return nil, errors.New("sesi login telah berakhir, silakan login ulang")
	}

	return &claims, nil
}

// SeedDefaultUsers membuat 5 akun bawaan jika koleksi "users" di Firestore masih kosong
func (s *AuthService) SeedDefaultUsers(ctx context.Context) error {
	iter := config.FirestoreClient.Collection("users").Limit(1).Documents(ctx)
	defer iter.Stop()

	_, err := iter.Next()
	if err != iterator.Done {
		return err
	}

	defaultPassword := strings.TrimSpace(os.Getenv("DEFAULT_STAFF_PASSWORD"))
	if defaultPassword == "" {
		defaultPassword = "mimeda2026"
		log.Println("[WARNING] DEFAULT_STAFF_PASSWORD kosong, menggunakan password awal bawaan untuk seeding akun.")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now()
	defaults := []models.User{
		{
			ID:           "USR-ADMIN-01",
			Username:     "admin",
			PasswordHash: string(hashed),
			FullName:     "Admin Dispatcher",
			Role:         models.RoleAdmin,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "USR-LEADER-01",
			Username:     "leader",
			PasswordHash: string(hashed),
			FullName:     "Leader Lapangan",
			Role:         models.RoleLeader,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:             "USR-TEK-ALPHA",
			Username:       "tek_alpha",
			PasswordHash:   string(hashed),
			FullName:       "Tim Alpha (Budi & Doni)",
			Role:           models.RoleTechnician,
			TechnicianTeam: "Tim Alpha (Budi & Doni)",
			IsActive:       true,
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		{
			ID:             "USR-TEK-BETA",
			Username:       "tek_beta",
			PasswordHash:   string(hashed),
			FullName:       "Tim Beta (Agus & Rian)",
			Role:           models.RoleTechnician,
			TechnicianTeam: "Tim Beta (Agus & Rian)",
			IsActive:       true,
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		{
			ID:             "USR-TEK-GAMMA",
			Username:       "tek_gamma",
			PasswordHash:   string(hashed),
			FullName:       "Tim Gamma (Eko & Fajar)",
			Role:           models.RoleTechnician,
			TechnicianTeam: "Tim Gamma (Eko & Fajar)",
			IsActive:       true,
			CreatedAt:      now,
			UpdatedAt:      now,
		},
	}

	for _, u := range defaults {
		if _, err := config.FirestoreClient.Collection("users").Doc(u.ID).Set(ctx, u); err != nil {
			return err
		}
	}

	log.Println("[OK] Berhasil membuat 5 akun default (admin, leader, tek_alpha, tek_beta, tek_gamma).")
	return nil
}

func (s *AuthService) Authenticate(ctx context.Context, username, password string) (*models.User, string, error) {
	cleanUsername := strings.ToLower(strings.TrimSpace(username))
	if cleanUsername == "" || password == "" {
		return nil, "", errors.New("ID pengguna dan kata sandi wajib diisi")
	}

	iter := config.FirestoreClient.Collection("users").
		Where("username", "==", cleanUsername).
		Limit(1).
		Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, "", errors.New("ID pengguna atau kata sandi salah")
	}
	if err != nil {
		return nil, "", err
	}

	var user models.User
	if err := doc.DataTo(&user); err != nil {
		return nil, "", err
	}
	if user.ID == "" {
		user.ID = doc.Ref.ID
	}

	if !user.IsActive {
		return nil, "", errors.New("akun dinonaktifkan, hubungi Admin")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("ID pengguna atau kata sandi salah")
	}

	now := time.Now()
	_, _ = doc.Ref.Update(ctx, []firestore.Update{
		{Path: "lastLoginAt", Value: now},
		{Path: "updatedAt", Value: now},
	})
	user.LastLoginAt = now

	token, err := s.GenerateToken(&user)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	doc, err := config.FirestoreClient.Collection("users").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var user models.User
	if err := doc.DataTo(&user); err != nil {
		return nil, err
	}
	if user.ID == "" {
		user.ID = doc.Ref.ID
	}
	return &user, nil
}

func (s *AuthService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	iter := config.FirestoreClient.Collection("users").Documents(ctx)
	defer iter.Stop()

	users := []models.User{}
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var u models.User
		if err := doc.DataTo(&u); err != nil {
			continue
		}
		if u.ID == "" {
			u.ID = doc.Ref.ID
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *AuthService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	cleanUsername := strings.ToLower(strings.TrimSpace(req.Username))
	if len(cleanUsername) < 3 || len(cleanUsername) > 40 {
		return nil, errors.New("username harus 3-40 karakter")
	}
	if len(req.Password) < 6 {
		return nil, errors.New("kata sandi minimal 6 karakter")
	}

	existingIter := config.FirestoreClient.Collection("users").
		Where("username", "==", cleanUsername).
		Limit(1).
		Documents(ctx)
	defer existingIter.Stop()
	if _, err := existingIter.Next(); err != iterator.Done {
		return nil, errors.New("username sudah digunakan")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	now := time.Now()
	user := models.User{
		ID:             fmt.Sprintf("USR-%d", now.UnixNano()),
		Username:       cleanUsername,
		PasswordHash:   string(hashed),
		FullName:       req.FullName,
		Role:           req.Role,
		TechnicianTeam: req.TechnicianTeam,
		IsActive:       isActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if _, err := config.FirestoreClient.Collection("users").Doc(user.ID).Set(ctx, user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) UpdateUser(ctx context.Context, id string, req models.UpdateUserRequest) error {
	updates := []firestore.Update{
		{Path: "updatedAt", Value: time.Now()},
	}

	if req.FullName != "" {
		updates = append(updates, firestore.Update{Path: "fullName", Value: req.FullName})
	}
	if req.Role != "" {
		updates = append(updates, firestore.Update{Path: "role", Value: req.Role})
	}
	if req.TechnicianTeam != "" {
		updates = append(updates, firestore.Update{Path: "technicianTeam", Value: req.TechnicianTeam})
	}
	if req.IsActive != nil {
		updates = append(updates, firestore.Update{Path: "isActive", Value: *req.IsActive})
	}
	if req.Password != "" {
		if len(req.Password) < 6 {
			return errors.New("kata sandi baru minimal 6 karakter")
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		updates = append(updates, firestore.Update{Path: "passwordHash", Value: string(hashed)})
	}

	_, err := config.FirestoreClient.Collection("users").Doc(id).Update(ctx, updates)
	return err
}

func (s *AuthService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("kata sandi baru minimal 6 karakter")
	}

	user, err := s.GetUserByID(ctx, userID)
	if err != nil {
		return errors.New("pengguna tidak ditemukan")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("kata sandi lama tidak sesuai")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = config.FirestoreClient.Collection("users").Doc(userID).Update(ctx, []firestore.Update{
		{Path: "passwordHash", Value: string(hashed)},
		{Path: "updatedAt", Value: time.Now()},
	})
	return err
}

func (s *AuthService) DeleteUser(ctx context.Context, id string) error {
	docRef := config.FirestoreClient.Collection("users").Doc(id)
	if _, err := docRef.Get(ctx); err != nil {
		return err
	}
	_, err := docRef.Delete(ctx)
	return err
}
