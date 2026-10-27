package middleware

import (
	"context"

	"github.com/rs/zerolog"
)

type contextKey struct{}

type RequestState struct {
	RequestID   string
	UserID      string
	UserRole    string
	Permissions []string
	Route       string
	Logger      *zerolog.Logger
}

func WithState(ctx context.Context, state *RequestState) context.Context {
	return context.WithValue(ctx, contextKey{}, state)
}

func State(ctx context.Context) *RequestState {
	if state, ok := ctx.Value(contextKey{}).(*RequestState); ok {
		return state
	}
	return &RequestState{}
}

func GetRequestID(ctx context.Context) string {
	return State(ctx).RequestID
}

func GetUserID(ctx context.Context) string {
	return State(ctx).UserID
}

func GetLogger(ctx context.Context) *zerolog.Logger {
	if logger := State(ctx).Logger; logger != nil {
		return logger
	}
	nop := zerolog.Nop()
	return &nop
}
