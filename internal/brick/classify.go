package brick

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("brickkiln retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
