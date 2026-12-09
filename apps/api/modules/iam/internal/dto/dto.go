package dto

import (
	"time"

	"pos/api/internal/core/auth"
	"pos/api/modules/iam/internal/models"
)

type Login struct {
	Username string `json:"username" validate:"required,max=60"`
	Password string `json:"password" validate:"required,max=200"`
}

type ChangePassword struct {
	Current string `json:"current_password" validate:"required,max=200"`
	New     string `json:"new_password" validate:"required,min=10,max=200"`
}

type UserCreate struct {
	Username    string   `json:"username" validate:"required,min=3,max=60"`
	Name        string   `json:"name" validate:"required,max=120"`
	Password    string   `json:"password" validate:"required,min=10,max=200"`
	PIN         string   `json:"pin" validate:"omitempty,numeric,min=4,max=6"`
	RoleID      string   `json:"role_id" validate:"required,mongodb"`
	AllBranches bool     `json:"all_branches"`
	BranchIDs   []string `json:"branch_ids" validate:"dive,mongodb"`
}

type UserUpdate struct {
	Name        string   `json:"name" validate:"required,max=120"`
	RoleID      string   `json:"role_id" validate:"required,mongodb"`
	AllBranches bool     `json:"all_branches"`
	BranchIDs   []string `json:"branch_ids" validate:"dive,mongodb"`
	Status      string   `json:"status" validate:"required,oneof=active archived"`
}

type ResetPassword struct {
	Password string `json:"password" validate:"required,min=10,max=200"`
}

type SetPIN struct {
	PIN string `json:"pin" validate:"required,numeric,min=4,max=6"`
}

type Role struct {
	Name        string   `json:"name" validate:"required,max=60"`
	Description string   `json:"description" validate:"max=200"`
	Permissions []string `json:"permissions" validate:"dive,max=80"`
}

// Session is returned by login and refresh.
type Session struct {
	AccessToken string         `json:"access_token"`
	ExpiresAt   time.Time      `json:"expires_at"`
	User        UserResponse   `json:"user"`
	Principal   auth.Principal `json:"principal"`
}

type UserResponse struct {
	models.User
	HasPIN bool `json:"has_pin"`
}

func NewUserResponse(u models.User) UserResponse { return UserResponse{User: u, HasPIN: u.HasPIN()} }
