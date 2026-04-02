package auth

type SendVerificationRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

type RegisterCompanyRequest struct {
	CompanyName string `json:"company_name" binding:"required" example:"Acme Corp"`
	Email       string `json:"email" binding:"required,email" example:"owner@acme.com"`
	Password    string `json:"password" binding:"required,min=6" example:"secret123"`
}

type VerifyEmailRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
	Code  string `json:"code" binding:"required" example:"123456"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

type ResetPasswordRequest struct {
	Email           string `json:"email" binding:"required,email" example:"user@example.com"`
	Code            string `json:"code" binding:"required" example:"123456"`
	NewPassword     string `json:"new_password" binding:"required,min=6" example:"newsecret123"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword" example:"newsecret123"`
}

type AcceptInviteRequest struct {
	Email           string `json:"email" binding:"required,email" example:"employee@acme.com"`
	Code            string `json:"code" binding:"required" example:"847291"`
	NewPassword     string `json:"new_password" binding:"required,min=6" example:"mypassword123"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword" example:"mypassword123"`
}
