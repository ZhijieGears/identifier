package data

import "github.com/ZhijieGears/gearkit/go/datapack/build"

// Recipes is a function, not a package-level map: nothing is built at package initialization (launchpad
// docs/platform/performance.md section 2).
func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{"phonemeta": phonemeta}
}
