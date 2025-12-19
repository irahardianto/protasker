package user

import "context"

type RegisterRequest struct {
	Email    string
	Password string
	Name     string
}

type LoginRequest struct {
	Email    string
	Password string
}

type LoginResponse struct {
	Token string
}

//encore:api public method=POST path=/user/register
func Register(ctx context.Context, req *RegisterRequest) error {
	return authService.Register(ctx, req.Email, req.Password, req.Name)
}

//encore:api public method=POST path=/user/login
func Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	token, err := authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{Token: token}, nil
}
