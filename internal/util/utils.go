package util

import (
	"context"
	"errors"
	"net"
	"strings"
)

func ValidateRequiredString(field *string, fieldName string) error {
	if field == nil {
		return errors.New(fieldName + " is required")
	}

	if strings.TrimSpace(*field) == "" {
		return errors.New(fieldName + " must not be empty")
	}

	return nil
}

func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout() || netErr.Temporary()
	}

	return false
}

func SafeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
