// Command heapprof writes a heap profile of the Gear's own code after every operation has run once,
// showing which tables hold its resident memory. Package initialisation runs before main, so turn
// on full sampling from outside: GODEBUG=memprofilerate=1 go run ./heapprof OUT.pb.gz, then
// go tool pprof -sample_index=inuse_space -top -cum BINARY OUT.pb.gz.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/ZhijieGears/identifier/gen"
	"github.com/ZhijieGears/identifier/ops"
)

func main() {
	for _, c := range []gen.CountryCheckRequestCountry{gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES} {
		ops.PersonalID(c, "x", time.Now())
		ops.BusinessID(c, "x")
		ops.Plate(c, "x")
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
	defer f.Close()
	if err := pprof.Lookup("heap").WriteTo(f, 0); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
