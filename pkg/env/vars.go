package env

import (
	"fmt"
	"os"
)

func MustGetString(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("%s was not set in your environment", key))
	}
	return val
}

func MaybeGetString(key string) *string {
	val := os.Getenv(key)
	if val == "" {
		return nil
	}
	return &val
}
