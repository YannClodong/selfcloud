package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
)

type HttpError struct {
	Code    int
	Message string
}

var ErrHttp = &HttpError{Code: 0, Message: ""}
var ErrNotFound = &HttpError{Code: http.StatusNotFound, Message: "not found"}
var ErrInternalServer = &HttpError{Code: http.StatusInternalServerError, Message: "internal server error"}

var _ error = &HttpError{}

func (e *HttpError) Error() string {
	return e.Message
}

func (e *HttpError) Is(target error) bool {
	t, ok := target.(*HttpError)
	if !ok {
		return false
	}
	return t.Code == 0 || e.Code == t.Code
}

func NewHttpError(code int, message string) *HttpError {
	return &HttpError{
		Code:    code,
		Message: message,
	}
}

var ServerErrorHandler server_gen.ErrorHandler = func(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	var resultError *server_gen.SelfcloudError
	if httpError, isHttpError := err.(*HttpError); isHttpError {
		resultError = &server_gen.SelfcloudError{
			Code:  httpError.Code,
			Error: httpError.Message,
		}
	} else {
		resultError = &server_gen.SelfcloudError{
			Code:  http.StatusInternalServerError,
			Error: err.Error(),
		}
	}

	errorJson, _ := json.Marshal(resultError)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resultError.Code)
	w.Write(errorJson)
}
