// Package reviews keeps reviews in its own SQL table.
package reviews

import (
	"embed"
	"io/fs"

	"github.com/gopcorn/kernel/sdk"
)

// The migrations are in the binary. The kernel applies them at startup.
//
//go:embed migrations/*.sql
var migrations embed.FS

type Feature struct{}

func (Feature) Name() string { return "reviews" }

func (Feature) Init(h sdk.Host) error {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	h.Schema(sdk.Schema{Migrations: sub})

	h.Handle(addOp(h))
	h.Handle(listOp(h))
	h.Handle(summaryOp(h)) // sqlc, Bun and SQL by hand in one transaction
	return nil
}
