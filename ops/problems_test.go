package ops

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ZhijieGears/identifier/gen"
)

func TestProblemsMatchContract(t *testing.T) {
	b, err := os.ReadFile("../contract/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`x-extensible-enum: \[([^\]]*)\]`).FindSubmatch(b)
	if m == nil {
		t.Fatal("contract has no x-extensible-enum for ValueProblem")
	}
	var want []gen.ValueProblem
	for _, v := range strings.Split(string(m[1]), ",") {
		want = append(want, gen.ValueProblem(strings.TrimSpace(v)))
	}
	if !slices.Equal(Problems, want) {
		t.Errorf("Problems = %v, contract lists %v", Problems, want)
	}
}
