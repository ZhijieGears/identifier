package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/identifier/v3"
	"github.com/ZhijieGears/identifier/v3/data"
)

func main() { build.Main(identifier.Manifest, data.Recipes()) }
