package phonemodel_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
	phonemodel "github.com/bowerbird-si/laravel-go-phone/model"
	phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

type contact struct {
	ID      int64           `json:"id"`
	Phone   phonemodel.E164 `json:"phone"`
	Raw     *phonemodel.Raw `json:"raw"`
	Country string          `json:"country"`
}

func (contact) TableName() string { return "contacts" }

type contactForm struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}

func (f *contactForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, phonevalidation.Rule().Mobile()))
}

func TestLaravelFormToModel(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(t.Context())
	if _, err := conn.Exec(ctx, "CREATE TABLE contacts (id INTEGER PRIMARY KEY, phone TEXT, raw TEXT, country TEXT)"); err != nil {
		t.Fatal(err)
	}
	client := webtest.New(t, &web.Kernel{Handler: func(r *web.Request) *web.Response {
		form, err := r.Validate[contactForm]()
		if err != nil {
			return web.Fail(err)
		}
		value, err := phonemodel.NewE164(form.Phone, form.Country)
		if err != nil {
			return web.Fail(err)
		}
		raw := phonemodel.Raw(form.Phone)
		row := contact{Phone: value, Raw: &raw, Country: form.Country}
		if err := model.Create(ctx, &row); err != nil {
			return web.Fail(err)
		}
		return web.JSON(row)
	}})
	client.PostJSON("/", map[string]any{"phone": "0470 12 34 56", "phone_country": "US"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertInvalid("phone")
	client.PostJSON("/", map[string]any{"phone": "0470 12 34 56", "phone_country": "BE"}).
		AssertOK().AssertJSONPath("phone", "+32470123456")

	raw := phonemodel.Raw("0470 12 34 56")
	read, err := model.Query[contact]().Find(ctx, 1)
	if err != nil || read.Raw == nil || *read.Raw != raw || read.Phone.Number().String() != "+32470123456" {
		t.Fatalf("read-back = %+v, %v", read, err)
	}
	n, err := read.Raw.Number(read.Country)
	if err != nil || !n.Equal(read.Phone.Number()) {
		t.Fatalf("raw conversion = %v, %v", n, err)
	}
	got, err := json.Marshal(read)
	if err != nil || string(got) != `{"id":1,"phone":"+32470123456","raw":"0470 12 34 56","country":"BE"}` {
		t.Fatalf("JSON = %s, %v", got, err)
	}
	if _, err := phonemodel.NewE164("+12005550123"); !errors.Is(err, phonemodel.ErrUnknownRegion) {
		t.Fatalf("regionless write failed to return an error: %v", err)
	}
	unchanged, err := model.Query[contact]().Find(ctx, read.ID)
	if err != nil || !unchanged.Phone.Number().Equal(read.Phone.Number()) {
		t.Fatalf("failed conversion changed the row: %+v, %v", unchanged, err)
	}

	absent := contact{}
	if err := model.Create(ctx, &absent); err != nil {
		t.Fatal(err)
	}
	null, err := model.Query[contact]().WhereNull("phone").WhereNull("raw").Find(ctx, absent.ID)
	if err != nil || !null.Phone.IsZero() || null.Raw != nil {
		t.Fatalf("NULL row = %+v, %v", null, err)
	}
	got, err = json.Marshal(null)
	if err != nil || string(got) != `{"id":2,"phone":null,"raw":null,"country":""}` {
		t.Fatalf("NULL JSON = %s, %v", got, err)
	}
}

func TestCastConversions(t *testing.T) {
	var canonical phonemodel.E164
	if err := canonical.Scan([]byte("+32 470 12 34 56")); err != nil {
		t.Fatal(err)
	}
	if err := canonical.Scan("0470123456"); !errors.Is(err, phonemodel.ErrUnknownRegion) || canonical.Number().String() != "+32470123456" {
		t.Fatalf("scan failure changed the field or returned the wrong error: %v, %v", canonical, err)
	}
	if err := canonical.Scan(int64(0)); !errors.Is(err, phonemodel.ErrInvalidStorageValue) {
		t.Fatalf("unexpected error from non-text value: %v", err)
	}
	if err := canonical.Scan(""); err != nil || !canonical.IsZero() {
		t.Fatalf("legacy empty text scan = %v, %v", canonical, err)
	}
	national := phone.New("1234567890", "US").WithLeniency(true)
	if _, err := phonemodel.AsE164(national); !errors.Is(err, phonemodel.ErrUnknownRegion) {
		t.Fatalf("lenient national hint allowed a write that cannot be read back: %v", err)
	}

	if _, err := phonemodel.Raw("0").Number("BE"); !errors.Is(err, phone.ErrUnparseable) {
		t.Fatalf("zero text was not treated as a number: %v", err)
	}
	if _, err := phonemodel.Raw("+12005550123").Number(); !errors.Is(err, phonemodel.ErrUnknownRegion) {
		t.Fatalf("regionless raw conversion = %v", err)
	}
}
