package model

import "errors"

// ValidationError 表示字段校验失败。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return e.Field + ": " + e.Message
	}
	return e.Message
}

// NewValidationError 构造校验错误。
func NewValidationError(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}

// IsValidationError 判断错误（或其包装链）是否为校验错误。
// 使用 errors.As 以兼容被 fmt.Errorf("%w", ...) 包裹的情况，
// 否则服务层包裹过的校验错误会在 handler 层被误判为未知错误，导致返回 500 而非 400。
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}
