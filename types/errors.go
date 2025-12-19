package types

import (
	"errors"
	"fmt"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrNotFound     = errors.New("not found")
	ErrRateLimited  = errors.New("rate limited")
)

// APIError 表示一次 HTTP 调用返回的非 2xx 响应。
// 可通过 errors.Is(err, types.ErrUnauthorized/ErrNotFound/ErrRateLimited) 做分类判断。
type APIError struct {
	StatusCode int
	Method     string
	URL        string
	Body       []byte

	Kind error
}

func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Kind != nil {
		return fmt.Sprintf("%s %s: status=%d (%v)", e.Method, e.URL, e.StatusCode, e.Kind)
	}
	return fmt.Sprintf("%s %s: status=%d", e.Method, e.URL, e.StatusCode)
}

func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Kind
}
