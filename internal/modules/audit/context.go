package audit

import (
	"context"

	"github.com/google/uuid"
)

type metaKey struct{}

// RequestMeta carries HTTP-derived fields for audit records.
type RequestMeta struct {
	ActorID   *uuid.UUID
	IPAddress string
	UserAgent string
	RequestID string
}

// WithRequestMeta stores RequestMeta on the context.
func WithRequestMeta(ctx context.Context, meta RequestMeta) context.Context {
	return context.WithValue(ctx, metaKey{}, meta)
}

// RequestMetaFrom returns RequestMeta from the context, or zero value.
func RequestMetaFrom(ctx context.Context) RequestMeta {
	if v, ok := ctx.Value(metaKey{}).(RequestMeta); ok {
		return v
	}
	return RequestMeta{}
}
