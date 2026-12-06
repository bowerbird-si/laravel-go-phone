package phonevalidation_test

import (
	"context"
	"testing"

	phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type cookbookContactInput struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}

func (c *cookbookContactInput) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Phone, rule.Required, phonevalidation.Rule()))
}

func TestCookbookValidationRecipes(t *testing.T) {
	mobileRule := rule.Message(
		phonevalidation.Rule().Country("BE", "NL", "FR").Mobile(),
		"Enter a valid mobile number.",
	)

	okForm := struct {
		Phone   string `json:"phone"`
		Country string `json:"phone_country"`
	}{Phone: "06 12 34 56 78", Country: "FR"}
	if errs, err := validation.Validate(context.Background(), &okForm,
		rule.Field(&okForm.Phone, rule.Required, mobileRule),
	); err != nil || len(errs) != 0 {
		t.Fatalf("expected valid FR mobile, got errs=%v err=%v", errs, err)
	}

	fixedForm := struct {
		Phone   string `json:"phone"`
		Country string `json:"phone_country"`
	}{Phone: "02 555 01 23", Country: "BE"}
	errs, err := validation.Validate(context.Background(), &fixedForm,
		rule.Field(&fixedForm.Phone, rule.Required, mobileRule),
	)
	if err != nil || len(errs.Messages("phone")) != 1 || errs.Messages("phone")[0] != "Enter a valid mobile number." {
		t.Fatalf("expected custom mobile error, got errs=%v err=%v", errs, err)
	}

	hotline := phonevalidation.Rule().DefaultCountries("BE", "NL").International()
	for _, input := range []string{"0470 12 34 56", "+44 20 7946 0958"} {
		f := struct {
			Phone string `json:"phone"`
		}{Phone: input}
		if errs, err := validation.Validate(context.Background(), &f,
			rule.Field(&f.Phone, rule.Required, hotline),
		); err != nil || len(errs) != 0 {
			t.Fatalf("hotline rejected %q: errs=%v err=%v", input, errs, err)
		}
	}

	payload := struct {
		Contacts []cookbookContactInput `json:"contacts"`
	}{
		Contacts: []cookbookContactInput{
			{Phone: "0470 12 34 56", Country: "BE"},
			{Phone: "06 12 34 56 78", Country: "FR"},
		},
	}
	if errs, err := (validation.Validator{}).Validate(
		context.Background(),
		validation.Input{Target: &payload},
	); err != nil || len(errs) != 0 {
		t.Fatalf("nested contacts failed: errs=%v err=%v", errs, err)
	}

	failing := struct {
		Contacts []cookbookContactInput `json:"contacts"`
	}{
		Contacts: []cookbookContactInput{
			{Phone: "0470 12 34 56", Country: "BE"},
			{Phone: "0470 12 34 56", Country: "US"},
		},
	}
	errs, err = (validation.Validator{}).Validate(
		context.Background(),
		validation.Input{Target: &failing},
	)
	if err != nil || len(errs.Messages("contacts.1.phone")) != 1 {
		t.Fatalf("expected failure at contacts.1.phone, got errs=%v err=%v", errs, err)
	}
}
