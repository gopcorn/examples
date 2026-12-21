// features/payments/payments.go

// Package payments is a feature of the kernel. It imports only the sdk.
package payments

import (
	"github.com/gopcorn/kernel/sdk"
)

// Feature is what the kernel loads.
type Feature struct{}

// Config is this feature's section of the config file: features.payments.
// An unknown key there stops startup. For a secret use the type
// sdk.SecretString and write the key with _env or _file added.
type Config struct {
	Greeting string `yaml:"greeting"` // what say answers with; the default is "Payments"
}

func (Feature) Name() string    { return "payments" }
func (Feature) Version() string { return "0.1.0" }

func (Feature) Init(h sdk.Host) error {
	h.Handle(topupOp(h))
	return nil
}
