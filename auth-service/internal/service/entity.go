package service

type AuthRequest struct {
	Username string `json:"username" validate:"required,min=8,max=20"`
	Password string `json:"password" validate:"required,min=8,max=64"`
}

type RefreshRequest struct {
	Token string `json:"token" validate:"required"`
}
