package caller

import "context"

// Caller 抽象了 service 所需的最小调用能力，用于避免子包依赖根包而产生循环依赖。
type Caller interface {
	Call(ctx context.Context, path, method string, data any, resData any) error
}
