package reviews

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/gopcorn/examples/shop/features/reviews/reviewsdb"
	"github.com/gopcorn/examples/shop/internal/kdb"
	"github.com/gopcorn/kernel/adapters/postgres"
	"github.com/gopcorn/kernel/kernel"
	"github.com/gopcorn/kernel/sdk"
)

var _ reviewsdb.DBTX = kdb.PGX{}

// rollbackOp writes with sqlc and with Bun, then fails.
type withRollback struct{ Feature }

func (f withRollback) Init(h sdk.Host) error {
	h.Handle(sdk.Op{Name: "rollback", Access: sdk.Public, Handle: sdk.JSON(func(ctx context.Context, _ sdk.Request, _ struct{}) (struct{}, error) {
		return struct{}{}, sdk.InSQL(ctx, h.Store(), func(db sdk.SQL) error {
			if err := reviewsdb.New(kdb.PGX{DB: db}).UpsertReview(ctx, reviewsdb.UpsertReviewParams{ProductID: "book", Author: "x", Stars: 1}); err != nil {
				return err
			}
			if _, err := kdb.Bun(db).NewInsert().Model(&reviewRow{ProductID: "book", Author: "y", Stars: 1}).Exec(ctx); err != nil {
				return err
			}
			if _, err := kdb.Bun(db).Begin(); err == nil {
				return errors.New("a second transaction opened")
			}
			return sdk.Err(409, "wanted", "roll back")
		})
	})})
	return f.Feature.Init(h)
}

func TestSummary(t *testing.T) {
	url := os.Getenv("SHOP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set SHOP_TEST_DATABASE_URL to an empty Postgres database")
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, url, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	k := kernel.New(kernel.WithStorage(postgres.New(pool)))
	if err := k.Use(withRollback{}); err != nil {
		t.Fatal(err)
	}
	if err := k.Start(); err != nil {
		t.Fatal(err)
	}
	call := func(op, body, user string) (int, string) {
		r := k.Dispatch(ctx, sdk.Request{Feature: "reviews", Op: op, Body: []byte(body), Caller: sdk.Caller{Kind: sdk.EndUser, Subject: user}})
		return r.Status, string(r.Body)
	}
	for user, body := range map[string]string{"ann": `{"product":"book","stars":5,"comment":"great read"}`, "bob": `{"product":"book","stars":1}`, "cy": `{"product":"book","stars":3,"comment":"Great gift"}`} {
		if code, b := call("add", body, user); code != 200 {
			t.Fatalf("add: %d %s", code, b)
		}
	}
	if code, b := call("rollback", `{}`, "ann"); code != 409 {
		t.Fatalf("rollback: %d %s", code, b)
	}
	code, got := call("summary", `{"product":"book","min_stars":3,"search":"GREAT"}`, "ann")
	if want := `{"total":3,"average":3,"authors":["ann","cy"],"silent":1}`; code != 200 || got != want {
		t.Fatalf("summary: %d %s, want %s", code, got, want)
	}
}
