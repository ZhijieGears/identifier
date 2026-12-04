// Package identifier is the identifier Gear: it validates and parses
// identifiers and codes. New returns the implementation of the generated
// interface, which launchpad calls in process; cmd/gear-identifier serves the
// same implementation on its own.
package identifier

import (
	"context"
	_ "embed"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/identifier/gen"
	"github.com/ZhijieGears/identifier/ops"
)

// Manifest is gear.yaml, served at /manifest.
//
//go:embed gear.yaml
var Manifest []byte

// Gear implements gen.Handler.
type Gear struct {
	now func() time.Time
}

var _ gen.Handler = (*Gear)(nil)

// New returns the Gear.
func New() *Gear { return &Gear{now: time.Now} }

func each[R any](values []string, check func(string) R) []R {
	out := make([]R, len(values))
	for i, v := range values {
		out[i] = check(v)
	}
	return out
}

func (g *Gear) CheckCnResidentId(_ context.Context, req *gen.CheckRequest) (*gen.CheckCnResidentIdOK, error) {
	today := g.now()
	return &gen.CheckCnResidentIdOK{Results: each(req.Values, func(v string) gen.CnResidentIdResult {
		return ops.CnResidentID(v, today)
	})}, nil
}

func (g *Gear) CheckUscc(_ context.Context, req *gen.CheckRequest) (*gen.CheckUsccOK, error) {
	return &gen.CheckUsccOK{Results: each(req.Values, ops.Uscc)}, nil
}

func (g *Gear) CheckOrgCode(_ context.Context, req *gen.CheckRequest) (*gen.CheckOrgCodeOK, error) {
	return &gen.CheckOrgCodeOK{Results: each(req.Values, ops.OrgCode)}, nil
}

func (g *Gear) CheckBankCard(_ context.Context, req *gen.CheckRequest) (*gen.CheckBankCardOK, error) {
	return &gen.CheckBankCardOK{Results: each(req.Values, ops.BankCard)}, nil
}

func (g *Gear) CheckIban(_ context.Context, req *gen.CheckRequest) (*gen.CheckIbanOK, error) {
	return &gen.CheckIbanOK{Results: each(req.Values, ops.Iban)}, nil
}

func (g *Gear) CheckBic(_ context.Context, req *gen.CheckRequest) (*gen.CheckBicOK, error) {
	return &gen.CheckBicOK{Results: each(req.Values, ops.Bic)}, nil
}

func (g *Gear) CheckVin(_ context.Context, req *gen.VinCheckRequest) (*gen.CheckVinOK, error) {
	require := req.RequireCheckDigit.Or(true)
	return &gen.CheckVinOK{Results: each(req.Values, func(v string) gen.VinResult {
		return ops.Vin(v, require)
	})}, nil
}

func (g *Gear) CheckContainer(_ context.Context, req *gen.CheckRequest) (*gen.CheckContainerOK, error) {
	return &gen.CheckContainerOK{Results: each(req.Values, ops.Container)}, nil
}

// NewError turns an error from an operation into a problem response.
func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

// Server returns the HTTP handler of the contract's operations, with the
// shared problem responses for requests the contract rejects.
func Server(g *Gear) (*gen.Server, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
