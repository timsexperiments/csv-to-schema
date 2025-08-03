package llm

import (
	"context"
)

type Client interface {
	Ask(ctx context.Context, request string) string
}
