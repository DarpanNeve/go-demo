package errs

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func NewHumaError(status int, message string, details ...error) huma.StatusError {
	httpErr := &HTTPError{
		Code:    MakeUpperCaseWithUnderscores(http.StatusText(status)),
		Message: message,
		Status:  status,
	}

	for _, detail := range details {
		if detail == nil {
			continue
		}

		fieldError := FieldError{Error: detail.Error()}
		if detailer, ok := detail.(huma.ErrorDetailer); ok {
			errorDetail := detailer.ErrorDetail()
			fieldError = FieldError{Field: errorDetail.Location, Error: errorDetail.Message}
		}

		httpErr.Errors = append(httpErr.Errors, fieldError)
	}

	httpErr.Override = len(httpErr.Errors) > 0 && status < http.StatusInternalServerError

	return httpErr
}
