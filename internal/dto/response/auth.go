package response

type UserResponse struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"display_name"`
	Email       *string `json:"email,omitempty"`
	Role        string  `json:"role"`
}

type OrganizationResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type LoginResponse struct {
	TokenType             string               `json:"token_type"`
	AccessToken           string               `json:"access_token"`
	AccessTokenExpiresIn  int                  `json:"access_token_expires_in"`
	RefreshToken          string               `json:"refresh_token"`
	RefreshTokenExpiresIn int                  `json:"refresh_token_expires_in"`
	User                  UserResponse         `json:"user"`
	Organization          OrganizationResponse `json:"organization"`
}

type MeResponse struct {
	User         UserResponse         `json:"user"`
	Organization OrganizationResponse `json:"organization"`
}

type StatusResponse struct {
	Status string `json:"status"`
}
