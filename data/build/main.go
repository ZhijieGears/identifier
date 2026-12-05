package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/identifier"
	"github.com/ZhijieGears/identifier/data"
)

func main() { build.Main(identifier.Manifest, data.Recipes) }
