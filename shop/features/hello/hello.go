// features/hello/hello.go

// Package hello is a feature of the kernel. It imports only the sdk.
package hello

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

// Feature is what the kernel loads.
type Feature struct{}

// Config is this feature's section of the config file: features.hello.
// An unknown key there stops startup. For a secret use the type
// sdk.SecretString and write the key with _env or _file added.
type Config struct {
	Greeting string `yaml:"greeting"` // what say answers with; the default is "Hello"
}

func (Feature) Name() string    { return "hello" }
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
	cfg := Config{Greeting: "Hello"}
	if err := h.Config(&cfg); err != nil {
		return err
	}
	// In a features process h.Log() does not add the name of the feature. The dashboard filters by it.
	log := h.Log().With("feature", "hello")
	h.Handle(sdk.Op{
		Name:   "say",
		Access: sdk.Public, // Public | User | Admin | Internal: always set it
		// Requires: []string{"hello:write"}, // with User or Admin: scopes the caller must also hold
		Request:  sayRequest{},
		Response: sayResponse{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in sayRequest) (sayResponse, error) {
			log.InfoContext(ctx, "say", "name", in.Name)
			return sayResponse{Message: cfg.Greeting + ", " + in.Name}, nil
		}),
	})
	return nil
}
