package http

import "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"

const (
	messageListed       = "success get list user"
	messageFetched      = "success get user"
	messageUpdated      = "success update user"
	messageDeleted      = "success delete user"
	messageFetchFailed  = "failed get user"
	messageUpdateFailed = "failed update user"
	messageDeleteFailed = "failed delete user"
)

type (
	UserUpdateRequest struct {
		Name       string `json:"name" form:"name" binding:"omitempty,min=2,max=100"`
		TelpNumber string `json:"telp_number" form:"telp_number" binding:"omitempty,min=8,max=20"`
		Email      string `json:"email" form:"email" binding:"omitempty,email"`
	}

	UserResponse struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Email      string `json:"email"`
		TelpNumber string `json:"telp_number"`
		Role       string `json:"role"`
		ImageUrl   string `json:"image_url"`
		IsVerified bool   `json:"is_verified"`
	}

	UserUpdateResponse struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		TelpNumber string `json:"telp_number"`
		Role       string `json:"role"`
		Email      string `json:"email"`
		IsVerified bool   `json:"is_verified"`
	}
)

func toResponse(user domain.User) UserResponse {
	return UserResponse{
		ID:         user.ID.String(),
		Name:       user.Name,
		Email:      user.Email,
		TelpNumber: user.TelpNumber,
		Role:       string(user.Role),
		ImageUrl:   user.ImageURL,
		IsVerified: user.IsVerified,
	}
}

func toUpdateResponse(user domain.User) UserUpdateResponse {
	return UserUpdateResponse{
		ID:         user.ID.String(),
		Name:       user.Name,
		TelpNumber: user.TelpNumber,
		Role:       string(user.Role),
		Email:      user.Email,
		IsVerified: user.IsVerified,
	}
}
