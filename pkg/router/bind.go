package router

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/wumuhengze/Yantai/pkg/errors"
	"github.com/wumuhengze/Yantai/pkg/response"
	"github.com/wumuhengze/Yantai/pkg/validate"
)

// Bind deserializes the request body as JSON and runs validation on the
// target struct.
//
// On any failure (JSON parse error or validation error) Bind automatically
// writes an error response via response.Error and returns the error. The
// handler can then short-circuit:
//
//	var req CreateUserReq
//	if err := router.Bind(c, &req); err != nil {
//	    return
//	}
//
// The returned error is the raw error from ShouldBindJSON or validate.Struct,
// allowing the caller to inspect it further if needed.
func Bind(c *gin.Context, obj any) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		response.Error(c.Writer, c.Request,
			errors.NewBusiness(errors.CodeBadRequest, "invalid request body: "+err.Error()))
		return err
	}

	if err := validate.Struct(obj); err != nil {
		var fieldErrs []errors.FieldError
		if vErrs, ok := err.(validator.ValidationErrors); ok {
			for _, fe := range vErrs {
				fieldErrs = append(fieldErrs, errors.FieldError{
					Field:   fe.StructField(),
					Message: validationErrorMessage(fe),
				})
			}
		}
		be := errors.NewBusiness(errors.CodeBadRequest, "validation failed")
		be.Details = fieldErrs
		response.Error(c.Writer, c.Request, be)
		return err
	}

	return nil
}

// validationErrorMessage returns a human-readable message for a single
// validation error based on its tag.
func validationErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "min":
		return fmt.Sprintf("Must be at least %s", fe.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s", fe.Param())
	case "len":
		return fmt.Sprintf("Must be exactly %s characters long", fe.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", fe.Param())
	case "gt":
		return fmt.Sprintf("Must be greater than %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", fe.Param())
	case "lt":
		return fmt.Sprintf("Must be less than %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", fe.Param())
	case "mobile":
		return "Must be a valid mobile phone number"
	case "idcard":
		return "Must be a valid ID card number"
	default:
		return fmt.Sprintf("Validation failed on '%s' rule", fe.Tag())
	}
}
