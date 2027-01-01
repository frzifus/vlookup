package macpack_test

import (
	"fmt"
	"strings"

	"github.com/frzifus/vlookup/pkg/macpack"
)

func ExampleNew() {
	csvData := "Registry,Assignment,Organization Name,Organization Address\n" +
		"MA-L,AABBCC,Example Vendor,1 Example St\n"

	mp, err := macpack.New(macpack.WithReaderSource(strings.NewReader(csvData)))
	if err != nil {
		panic(err)
	}

	if org := mp.Get("aa:bb:cc:dd:ee:ff"); org != nil {
		fmt.Printf("%s - %s\n", org.Name, org.Address)
	}
	// Output:
	// Example Vendor - 1 Example St
}
