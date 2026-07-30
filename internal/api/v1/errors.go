package v1

import (
	"errors"

	connectrpc "connectrpc.com/connect"

	"github.com/jessemolina/pigskin/internal/domain/league"
)

// mapError translates pigskin domain errors into Connect RPC status
// codes. Unknown errors surface as CodeInternal — the original error
// stays wrapped so structured logs retain the message.
func mapError(err error) error {
	switch {
	case errors.Is(err, league.ErrNotFound):
		return connectrpc.NewError(connectrpc.CodeNotFound, err)
	case errors.Is(err, league.ErrInvalidSource),
		errors.Is(err, league.ErrInvalidDraftStatus):
		return connectrpc.NewError(connectrpc.CodeInvalidArgument, err)
	default:
		return connectrpc.NewError(connectrpc.CodeInternal, err)
	}
}
