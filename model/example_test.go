package phonemodel_test

import (
	"encoding/json"
	"fmt"

	phonemodel "github.com/bowerbird-si/laravel-go-phone/model"
)

func Example() {
	stored, err := phonemodel.NewE164("0470 12 34 56", "BE")
	if err != nil {
		fmt.Println(err)
		return
	}
	value, _ := stored.Value()
	fmt.Println(value)

	raw := phonemodel.Raw("0470 12 34 56")
	number, err := raw.Number("BE")
	fmt.Println(number, err)

	var missing *phonemodel.Raw
	out, _ := json.Marshal(struct {
		Phone phonemodel.E164 `json:"phone"`
		Raw   *phonemodel.Raw `json:"raw"`
	}{Raw: missing})
	fmt.Println(string(out))
	// Output:
	// +32470123456
	// +32470123456 <nil>
	// {"phone":null,"raw":null}
}
