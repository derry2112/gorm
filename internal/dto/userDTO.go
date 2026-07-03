package dto

import "go.mod/internal/model"

type RoleResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type UserResponse struct {
	ID    uint          `json:"id"`
	Name  string        `json:"name"`
	Email string        `json:"email"`
	Role  *RoleResponse `json:"role,omitempty"`
}

func ToUserResponse(user *model.User) UserResponse {
	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	if user.RoleID != 0 {
		resp.Role = &RoleResponse{
			ID:   user.Role.ID,
			Name: user.Role.RoleName,
		}
	}
	return resp
}
