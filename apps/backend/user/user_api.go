package user

import "context"

type UpdateProfileRequest struct {
	Email       string
	DisplayName string
}

//encore:api public method=PATCH path=/user/profile
func UpdateProfile(ctx context.Context, req *UpdateProfileRequest) error {
	return authService.UpdateUser(ctx, req.Email, req.DisplayName)
}
