package request

type TeacherLoginRequest struct {
	OrganizationSlug string `json:"organization_slug" binding:"required,max=80"`
	Email            string `json:"email" binding:"required,email,max=254"`
	Password         string `json:"password" binding:"required,max=128"`
}

type StudentLoginRequest struct {
	OrganizationSlug string `json:"organization_slug" binding:"required,max=80"`
	StudentCode      string `json:"student_code" binding:"required,max=40"`
	PIN              string `json:"pin" binding:"required,max=32"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=256"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=256"`
}
