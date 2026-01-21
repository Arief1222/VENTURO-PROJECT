package utils

import (
	"net/http"

	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ParamsID struct {
	ID string `uri:"id" validate:"required,uuid"`
}

func (p ParamsID) GetID() uuid.UUID {
	userID, err := uuid.Parse(p.ID)
	if err != nil {
		return uuid.Nil
	}
	return userID
}

func BindRequest[T any](c *gin.Context, req *T) error {
	return c.ShouldBind(req)
}

func ValidateRequest(v validator.Validator, req any) error {
	return v.Validate(req)
}

func BindAndValidate[T any](c *gin.Context, v validator.Validator, req *T) error {
	if err := c.ShouldBind(req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return err
	}

	if err := c.ShouldBindUri(req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "Invalid request URI", err.Error())
		return err
	}

	if err := v.Validate(req); err != nil {
		ErrorValidationResponse(c, err)
		return err
	}

	return nil
}
