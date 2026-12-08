package dto

import "github.com/google/uuid"

type Principal struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	SessionID      uuid.UUID
	Role           string
}

type TeacherLoginInput struct {
	OrganizationSlug string
	Email            string
	Password         string
}

type StudentLoginInput struct {
	OrganizationSlug string
	StudentCode      string
	PIN              string
}

type AuthenticatedUser struct {
	ID          uuid.UUID
	DisplayName string
	Email       *string
	Role        string
}

type OrganizationInfo struct {
	ID   uuid.UUID
	Name string
	Slug string
}

type AuthResult struct {
	AccessToken           string
	AccessTokenExpiresIn  int
	RefreshToken          string
	RefreshTokenExpiresIn int
	User                  AuthenticatedUser
	Organization          OrganizationInfo
}

type MeResult struct {
	User         AuthenticatedUser
	Organization OrganizationInfo
}
