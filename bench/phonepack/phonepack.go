package phonepack

import (
	"io"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/identifier/v3"
	"github.com/ZhijieGears/identifier/v3/data"
	"github.com/ZhijieGears/identifier/v3/ops"
)

func Open(root string) *ops.Phones {
	dir, err := os.MkdirTemp("", "phonemeta")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	args := []string{"build", "phonemeta", filepath.Join(root, "data", "phonemeta", "sources"), dir}
	if err := build.Run(identifier.Manifest, data.Recipes(), args, io.Discard); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, "phonemeta.gpk")
	if err != nil {
		panic(err)
	}
	phones, err := data.PhonesOf(p)
	if err != nil {
		panic(err)
	}
	return phones
}
