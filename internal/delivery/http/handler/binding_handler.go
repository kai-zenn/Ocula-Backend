package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/response"
)

// bindJSON melakukan binding payload JSON request ke struct tujuan dan memetakan error validasinya.
func bindJSON(c *gin.Context, dst any) error {
	if err := c.ShouldBindJSON(dst); err != nil {
		return mapBindError(err)
	}
	return nil
}

// mapBindError menerjemahkan error binding Gin/validator menjadi apperr yang konsisten.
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
		return apperr.BadRequest("Permintaan mengandung field yang tidak valid.", details...)
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return apperr.BadRequest("Tipe data pada salah satu field tidak sesuai.", apperr.Detail{Field: typeErr.Field, Reason: "invalid_type"})
	}
	if errors.Is(err, io.EOF) {
		return apperr.BadRequest("Body permintaan wajib diisi.", apperr.Detail{Field: "body", Reason: "required"})
	}
	return apperr.BadRequest("Format JSON pada body permintaan tidak valid.", apperr.Detail{Field: "body", Reason: "invalid_json"})
}

// parseUUIDParam membaca dan memvalidasi parameter path berbentuk UUID.
func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.Error(c, apperr.BadRequest("parameter "+name+" tidak valid"))
		return uuid.Nil, false
	}
	return id, true
}
