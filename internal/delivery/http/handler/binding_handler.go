package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/pkgs/apperr"
)

func bindJSON(c *gin.Context, dst any) error {
	if err := c.ShouldBindJSON(dst); err != nil {
		return mapBindError(err)
	}
	return nil
}

func mapBindError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperr.PayloadTooLarge()
	}

	var invalid validator.ValidationErrors
	if errors.As(err, &invalid) {
		details := make([]apperr.Detail, 0, len(invalid))
		for _, fe := range invalid {
			details = append(details, apperr.Detail{Field: fe.Field(), Reason: fe.Tag()})
		}
		return apperr.BadRequest("The request contains invalid fields.", details...)
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return apperr.BadRequest("A request field has an invalid type.", apperr.Detail{Field: typeErr.Field, Reason: "invalid_type"})
	}
	if errors.Is(err, io.EOF) {
		return apperr.BadRequest("Request body is required.", apperr.Detail{Field: "body", Reason: "required"})
	}
	return apperr.BadRequest("Request body contains invalid JSON.", apperr.Detail{Field: "body", Reason: "invalid_json"})
}


func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
  id, err := uuid.Parse(c.Param(name))
  if err != nil {
    response.Error(c, apperr.BadRequest("invalid "+name))
    return uuid.Nil, false
  }
  return id, true
}
