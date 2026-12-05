package identifier

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/identifier/v3/data"
	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	now           func() time.Time
	phones        *ops.Phones
	phonesMissing error
}

var _ gen.Handler = (*Gear)(nil)

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	g := &Gear{now: time.Now}
	switch p, err := s.Get("phonemeta"); {
	case errors.Is(err, datapack.ErrMissing):
		g.phonesMissing = err
	case err != nil:
		return nil, err
	default:
		if g.phones, err = data.PhonesOf(p); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func each[R any](values []string, check func(string) R) []R {
	out := make([]R, len(values))
	for i, v := range values {
		out[i] = check(v)
	}
	return out
}

func (g *Gear) CheckPersonalId(_ context.Context, req *gen.CountryCheckRequest) (*gen.CheckPersonalIdOK, error) {
	today := g.now()
	return &gen.CheckPersonalIdOK{Results: each(req.Values, func(v string) gen.PersonalIdResult {
		return ops.PersonalID(req.Country, v, today)
	})}, nil
}

func (g *Gear) CheckBusinessId(_ context.Context, req *gen.CountryCheckRequest) (*gen.CheckBusinessIdOK, error) {
	return &gen.CheckBusinessIdOK{Results: each(req.Values, func(v string) gen.BusinessIdResult {
		return ops.BusinessID(req.Country, v)
	})}, nil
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

func (g *Gear) CheckIsbn(_ context.Context, req *gen.CheckRequest) (*gen.CheckIsbnOK, error) {
	return &gen.CheckIsbnOK{Results: each(req.Values, ops.Isbn)}, nil
}

func (g *Gear) CheckImei(_ context.Context, req *gen.CheckRequest) (*gen.CheckImeiOK, error) {
	return &gen.CheckImeiOK{Results: each(req.Values, ops.Imei)}, nil
}

func (g *Gear) CheckLei(_ context.Context, req *gen.CheckRequest) (*gen.CheckLeiOK, error) {
	return &gen.CheckLeiOK{Results: each(req.Values, ops.Lei)}, nil
}

func (g *Gear) CheckIsin(_ context.Context, req *gen.CheckRequest) (*gen.CheckIsinOK, error) {
	return &gen.CheckIsinOK{Results: each(req.Values, ops.Isin)}, nil
}

func (g *Gear) CheckWaybill(_ context.Context, req *gen.CheckRequest) (*gen.CheckWaybillOK, error) {
	return &gen.CheckWaybillOK{Results: each(req.Values, ops.Waybill)}, nil
}

func (g *Gear) ParseMrz(_ context.Context, req *gen.MrzRequest) (*gen.ParseMrzOK, error) {
	today := g.now()
	return &gen.ParseMrzOK{Results: each(req.Values, func(v string) gen.MrzResult { return ops.Mrz(v, today) })}, nil
}

func (g *Gear) CheckPlate(_ context.Context, req *gen.CountryCheckRequest) (*gen.CheckPlateOK, error) {
	return &gen.CheckPlateOK{Results: each(req.Values, func(v string) gen.PlateResult { return ops.Plate(req.Country, v) })}, nil
}

func (g *Gear) CheckTravelDocument(_ context.Context, req *gen.CountryCheckRequest) (*gen.CheckTravelDocumentOK, error) {
	return &gen.CheckTravelDocumentOK{Results: each(req.Values, func(v string) gen.TravelDocumentResult {
		return ops.TravelDocument(req.Country, v)
	})}, nil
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

func (g *Gear) CheckStandard(_ context.Context, req *gen.StandardCheckRequest) (*gen.CheckStandardOK, error) {
	today := g.now()
	statuses := ops.NewStandardIndex(req.Statuses, today)
	return &gen.CheckStandardOK{Results: each(req.Values, func(v string) gen.StandardResult {
		return ops.Standard(v, today, statuses)
	})}, nil
}

func (g *Gear) CheckPhone(_ context.Context, req *gen.PhoneCheckRequest) (*gen.CheckPhoneOK, error) {
	if g.phones == nil {
		return nil, g.phonesMissing
	}
	country := req.Country.Or("")
	results := make([]gen.PhoneResult, len(req.Values))
	for i, v := range req.Values {
		r, err := ops.Phone(g.phones, country, v)
		if err != nil {
			return nil, err
		}
		results[i] = r
	}
	return &gen.CheckPhoneOK{Results: results}, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
