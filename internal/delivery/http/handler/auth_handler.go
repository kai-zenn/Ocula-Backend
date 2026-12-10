package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/delivery/http/middleware"
	reqdto "ocula-backend/internal/dto/request"
	respdto "ocula-backend/internal/dto/response"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/usecase"
)

type AuthHandler struct {
	auth usecase.IAuthUsecase
}

func NewAuthHandler(auth usecase.IAuthUsecase) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) TeacherLogin(c *gin.Context) {
	var req reqdto.TeacherLoginRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.auth.TeacherLogin(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, toLoginResponse(result))
}

func (h *AuthHandler) StudentLogin(c *gin.Context) {
	var req reqdto.StudentLoginRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.auth.StudentLogin(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, toLoginResponse(result))
}

func (h *AuthHandler) TeacherRegister(c *gin.Context) {
  var req reqdto.RegisterTeacherRequest
  if err := bindJSON(c, &req); err != nil {
    response.Error(c, err)
    return
  }
  result, err := h.auth.TeacherRegister(c.Request.Context(), req) 
  if err != nil {
    response.Error(c, err)
    return
  }

  response.Data(c, http.StatusOK, toRegisterResponse(result))
}

func (h *AuthHandler) StudentRegister(c *gin.Context) {
  var req reqdto.RegisterStudentRequest
  if err := bindJSON(c, &req); err != nil {
    response.Error(c, err)
    return
  }
  result, err := h.auth.StudentRegister(c.Request.Context(), req) 
  if err != nil {
    response.Error(c, err)
    return
  }

  response.Data(c, http.StatusOK, toRegisterResponse(result))
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req reqdto.RefreshRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, toLoginResponse(result))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req reqdto.LogoutRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func (h *AuthHandler) Me(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	result, err := h.auth.Me(c.Request.Context(), principal)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, respdto.MeResponse{
		User: toUserResponse(result.User),
	})
}

func toLoginResponse(r *respdto.AuthResult) respdto.LoginResponse {
	return respdto.LoginResponse{
		TokenType:             "Bearer",
		AccessToken:           r.AccessToken,
		AccessTokenExpiresIn:  r.AccessTokenExpiresIn,
		RefreshToken:          r.RefreshToken,
		RefreshTokenExpiresIn: r.RefreshTokenExpiresIn,
		User:                  toUserResponse(r.User),
	}
}

func toRegisterResponse(r *respdto.AuthResult) respdto.RegisterReponse {
	return toLoginResponse(r)
}

func toUserResponse(u respdto.AuthenticatedUser) respdto.UserResponse {
	return respdto.UserResponse{
		ID:              u.ID.String(),
		DisplayName:     u.DisplayName,
		Email:           u.Email,
		InstitutionName: u.InstitutionName,
		Role:            u.Role,
	}
}
