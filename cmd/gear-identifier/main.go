package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/identifier/v3"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "identifier", Version: version, Manifest: identifier.Manifest, Open: identifier.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
