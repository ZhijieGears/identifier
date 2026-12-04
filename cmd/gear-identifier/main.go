// Command gear-identifier serves the identifier Gear on its own:
//
//	gear-identifier serve --socket PATH | --port N
package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/identifier"
)

// version is set by the release build (-ldflags "-X main.version=vX.Y.Z").
var version = "dev"

func main() {
	srv, err := identifier.Server(identifier.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "identifier", Version: version, Manifest: identifier.Manifest, Handler: srv,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
