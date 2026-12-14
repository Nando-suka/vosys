package service

import "voting-system/models"

// AdminPublic is the API-safe admin representation (no password hash).
type AdminPublic struct {
	ID     uint   `json:"id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Active bool   `json:"active"`
}

func ToAdminPublic(admin *models.Admin) AdminPublic {
	return AdminPublic{
		ID:     admin.ID,
		Email:  admin.Email,
		Name:   admin.Name,
		Role:   admin.Role,
		Active: admin.Active,
	}
}
