package notifier

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

// order has the fields of the event that notifier uses.
type order struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Product string `json:"product"`
}

type inbox struct {
	Messages []string `json:"messages"`
}

func inboxKey(user string) string { return "inbox:" + user }

// loadInbox returns the inbox of a user. A user without messages has an
// empty inbox. The event handler and the "inbox" operation both need it.
func loadInbox(ctx context.Context, tx sdk.Tx, user string) (inbox, error) {
	in, err := sdk.GetJSON[inbox](ctx, tx, inboxKey(user))
	if errors.Is(err, sdk.ErrNotFound) {
		return inbox{Messages: []string{}}, nil
	}
	return in, err
}
