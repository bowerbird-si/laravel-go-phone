package phone_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-phone"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(phone.Version != "")
	// Output: true
}
