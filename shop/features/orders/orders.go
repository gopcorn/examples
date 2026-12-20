// features/orders/orders.go

// Package orders is a feature of the kernel. It imports only the sdk.
package orders

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

// Feature is what the kernel loads.
type Feature struct{}

// Config is this feature's section of the config file: features.orders.
// An unknown key there stops startup. For a secret use the type
// sdk.SecretString and write the key with _env or _file added.
type Config struct {
	Greeting string `yaml:"greeting"` // what say answers with; the default is "Orders"
}

func (Feature) Name() string    { return "orders" }
func (Feature) Version() string { return "0.1.0" }

type sayRequest struct {
	Name string `json:"name"`
}

// Validate is called by sdk.JSON; an error becomes a 422 answer with the
// error text as its message.
func (r *sayRequest) Validate() error {
	if r.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

type sayResponse struct {
	Message string `json:"message"`
}

func (Feature) Init(h sdk.Host) error {
	cfg := Config{Greeting: "Orders"}
	if err := h.Config(&cfg); err != nil {
		return err
	}
	h.Handle(sdk.Op{
		Name:   "say",
		Access: sdk.Public, // Public | User | Admin | Internal: always set it
		// Requires: []string{"orders:write"}, // with User or Admin: scopes the caller must also hold
		Request:  sayRequest{},
		Response: sayResponse{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in sayRequest) (sayResponse, error) {
			h.Log().InfoContext(ctx, "say", "name", in.Name)
			return sayResponse{Message: cfg.Greeting + ", " + in.Name}, nil
		}),
	})
	return nil
}
