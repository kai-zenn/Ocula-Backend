package request

type TeacherLoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=128"`
}

type StudentLoginRequest struct {
	StudentCode string `json:"student_code" binding:"required,max=40"`
	PIN         string `json:"pin" binding:"required,max=32"`
}

type TeacherLoginInput struct {
	Email    string
	Password string
}

type StudentLoginInput struct {
	StudentCode string
	PIN         string
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=256"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=256"`
}

type RegisterTeacherRequest struct {
	DisplayName string `json:"display_name" binding:"required,notblank,max=120"`
	Email       string `json:"email" binding:"required,email,max=254"`
	Password    string `json:"password" binding:"required,min=8,max=128"`
}

type RegisterStudentRequest struct {
	DisplayName string `json:"display_name" binding:"required,notblank,max=120"`
	StudentCode string `json:"student_code" binding:"required,max=40"`
	PIN         string `json:"pin" binding:"required,max=32"`
}
