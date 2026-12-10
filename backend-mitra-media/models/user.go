package models

import "time"

type UserRole string

const (
	RoleAdmin      UserRole = "admin"
	RoleLeader     UserRole = "leader"
	RoleTechnician UserRole = "technician"
)

type User struct {
	ID             string    `json:"id" firestore:"id"`
	Username       string    `json:"username" firestore:"username"`
	PasswordHash   string    `json:"-" firestore:"passwordHash"`
	FullName       string    `json:"fullName" firestore:"fullName"`
	Role           UserRole  `json:"role" firestore:"role"`
	TechnicianTeam string    `json:"technicianTeam,omitempty" firestore:"technicianTeam,omitempty"`
	Email          string    `json:"email,omitempty" firestore:"email,omitempty"`
	IsActive       bool      `json:"isActive" firestore:"isActive"`
	LastLoginAt    time.Time `json:"lastLoginAt,omitempty" firestore:"lastLoginAt,omitempty"`
	CreatedAt      time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" firestore:"updatedAt"`
}

type LoginRequest struct {
	Username string `json:"username"`
	UserID   string `json:"userId"` // Alias untuk kompatibilitas field input ID Pengguna di Flutter
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username       string   `json:"username"`
	Password       string   `json:"password"`
	FullName       string   `json:"fullName"`
	Email          string   `json:"email"`
	Role           UserRole `json:"role"`
	TechnicianTeam string   `json:"technicianTeam"`
}

type CreateUserRequest struct {
	Username       string   `json:"username"`
	Password       string   `json:"password"`
	FullName       string   `json:"fullName"`
	Role           UserRole `json:"role"`
	TechnicianTeam string   `json:"technicianTeam"`
	Email          string   `json:"email"`
	IsActive       *bool    `json:"isActive"`
}

type UpdateUserRequest struct {
	FullName       string   `json:"fullName"`
	Role           UserRole `json:"role"`
	TechnicianTeam string   `json:"technicianTeam"`
	Password       string   `json:"password"`
	Email          string   `json:"email"`
	IsActive       *bool    `json:"isActive"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}
