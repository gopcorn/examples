// Package hello is the smallest feature: two operations and no storage.
//
// It shows the parts that every feature has: a name, Init, an operation with an
// access level, a typed handler with Validate, and a version.
package hello

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

type Feature struct{}

func (Feature) Name() string    { return "hello" }
func (Feature) Version() string { return "1.0.0" }

type sayReq struct {
	Name string `json:"name"`
}

// Validate runs before the handler. An error becomes 422 invalid_request.
func (r *sayReq) Validate() error {
	if r.Name == "" {
		return sdk.Err(422, "invalid_request", "name is required")
	}
	return nil
}

type sayResp struct {
	Message string `json:"message"`
}

type whoResp struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Tenant  string `json:"tenant,omitempty"`
	Scopes  string `json:"scopes,omitempty"`
}

func (Feature) Init(h sdk.Host) error {
	// Public: anyone may call it, signed in or not.
	h.Handle(sdk.Op{
		Name:     "say",
		Access:   sdk.Public,
		Request:  sayReq{Name: "Sam"}, // example bodies feed GET /admin/catalog
		Response: sayResp{Message: "hello Sam"},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in sayReq) (sayResp, error) {
			h.Log().InfoContext(ctx, "say", "name", in.Name)
			return sayResp{Message: "hello " + in.Name}, nil
		}),
	})
	// User: the caller must be signed in. The sign-in config of the kernel
	// decides who the caller is; the feature only reads r.Caller.
	h.Handle(sdk.Op{
		Name:   "whoami",
		Access: sdk.User,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (whoResp, error) {
			kinds := map[sdk.CallerKind]string{sdk.Anonymous: "anonymous", sdk.EndUser: "user", sdk.Operator: "operator", sdk.FromFeature: "feature"}
			return whoResp{Kind: kinds[r.Caller.Kind], Subject: r.Caller.Subject, Tenant: r.Caller.Tenant, Scopes: string(r.Caller.Scopes)}, nil
		}),
	})
	return nil
}
