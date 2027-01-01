package arp_test

import (
	"fmt"
	"strings"

	"github.com/frzifus/vlookup/pkg/arp"
)

func ExampleParseEntries() {
	cache := "IP address       HW type     Flags       HW address           Mask     Device\n" +
		"192.168.1.1      0x1         0x2         aa:bb:cc:dd:ee:ff    *        eth0\n"

	for _, e := range arp.ParseEntries(strings.NewReader(cache)) {
		fmt.Printf("%s %s\n", e.Address, e.Mac)
	}
	// Output:
	// 192.168.1.1 aa:bb:cc:dd:ee:ff
}
