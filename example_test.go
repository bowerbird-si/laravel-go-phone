package phone_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-phone"
)

func Example() {
	number, err := phone.Parse("0470 12 34 56", "BE")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(number)
	// Output: +32470123456
}
