package handler

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/newrelic/go-agent/v3/integrations/nrpkgerrors"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sriniously/go-boilerplate/internal/errs"
	"github.com/sriniously/go-boilerplate/internal/middleware"
	"github.com/sriniously/go-boilerplate/internal/server"
	"github.com/sriniously/go-boilerplate/internal/sqlerr"
)

type Handler struct {
	server *server.Server
}

func NewHandler(s *server.Server) Handler {
	return Handler{server: s}
}

func Register[I, O any](api huma.API, op huma.Operation, fn func(ctx context.Context, in *I) (*O, error)) {
	huma.Register(api, op, func(ctx context.Context, in *I) (*O, error) {
		out, err := fn(ctx, in)
		if err != nil {
			return nil, toStatusError(ctx, err)
		}
		return out, nil
	})
}

func toStatusError(ctx context.Context, err error) error {
	var statusErr huma.StatusError
	if errors.As(err, &statusErr) {
		return err
	}

	converted := sqlerr.HandleError(err)

	var httpErr *errs.HTTPError
	if !errors.As(converted, &httpErr) {
		httpErr = errs.NewInternalServerError()
	}

	middleware.GetLogger(ctx).Error().Stack().
		Err(err).
		Int("status", httpErr.Status).
		Str("error_code", httpErr.Code).
		Msg(httpErr.Message)

	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.NoticeError(nrpkgerrors.Wrap(err))
	}

	return httpErr
}
