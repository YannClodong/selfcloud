package utils

import (
	"github.com/YannClodong/selfcloud/selfcloud_backend/server_gen"
)

func Coalesce[T any](defaultValue T, value ...*T) T {
	for _, v := range value {
		if v != nil {
			return *v
		}
	}
	return defaultValue
}
func CoalesceString(defaultValue string, value ...*string) string {
	for _, v := range value {
		if v == nil {
			continue
		}
		if *v != "" {
			return *v
		}
	}
	return defaultValue
}

func NewOptString(value *string) *server_gen.OptString {
	return &server_gen.OptString{
		Set:   value != nil,
		Value: Coalesce("", value),
	}
}
