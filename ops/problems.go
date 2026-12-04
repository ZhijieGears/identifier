package ops

import "github.com/ZhijieGears/identifier/gen"

// The contract declares ValueProblem as an extensible enum, so the generated code has no constants;
// these are the values, and TestProblemsMatchContract keeps them equal to the contract's list.
const (
	ProblemEmpty       gen.ValueProblem = "empty"
	ProblemLength      gen.ValueProblem = "length"
	ProblemCharset     gen.ValueProblem = "charset"
	ProblemChecksum    gen.ValueProblem = "checksum"
	ProblemOrgChecksum gen.ValueProblem = "org_checksum"
	ProblemBirthDate   gen.ValueProblem = "birth_date"
	ProblemRegionCode  gen.ValueProblem = "region_code"
	ProblemCategory    gen.ValueProblem = "category"
	ProblemCountry     gen.ValueProblem = "country"
	ProblemDate        gen.ValueProblem = "date"
)

// Problems lists every value in the contract's order.
var Problems = []gen.ValueProblem{
	ProblemEmpty, ProblemLength, ProblemCharset, ProblemChecksum, ProblemOrgChecksum,
	ProblemBirthDate, ProblemRegionCode, ProblemCategory, ProblemCountry, ProblemDate,
}
