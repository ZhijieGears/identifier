// Go 1.27: package initialisation runs before main, so full sampling is turned on from outside:
// GODEBUG=memprofilerate=1.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/ops"
)

func main() {
	for _, c := range []gen.CountryCheckRequestCountry{gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES} {
		ops.PersonalID(c, "x", time.Now())
		ops.BusinessID(c, "x")
		ops.Plate(c, "x")
		ops.TravelDocument(c, "x")
	}
	ops.BankCard("x")
	ops.Iban("x")
	ops.Bic("x")
	ops.Vin("x", true)
	ops.Container("x")
	ops.Isbn("x")
	ops.Imei("x")
	ops.Lei("x")
	ops.Isin("x")
	ops.Waybill("x")
	ops.Mrz("x", time.Now())
	runtime.GC()
	runtime.GC()
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	err = pprof.Lookup("heap").WriteTo(f, 0)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
