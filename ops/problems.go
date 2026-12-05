package ops

import "github.com/ZhijieGears/identifier/v3/gen"

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	ProblemEmpty         gen.ValueProblem = "empty"
	ProblemLength        gen.ValueProblem = "length"
	ProblemCharset       gen.ValueProblem = "charset"
	ProblemChecksum      gen.ValueProblem = "checksum"
	ProblemOrgChecksum   gen.ValueProblem = "org_checksum"
	ProblemBirthDate     gen.ValueProblem = "birth_date"
	ProblemRegionCode    gen.ValueProblem = "region_code"
	ProblemCategory      gen.ValueProblem = "category"
	ProblemCountry       gen.ValueProblem = "country"
	ProblemDate          gen.ValueProblem = "date"
	ProblemBody          gen.ValueProblem = "body"
	ProblemFormat        gen.ValueProblem = "format"
	ProblemYear          gen.ValueProblem = "year"
	ProblemWithdrawn     gen.ValueProblem = "withdrawn"
	ProblemNotInForce    gen.ValueProblem = "not_in_force"
	ProblemNumberingPlan gen.ValueProblem = "numbering_plan"
)

var Problems = []gen.ValueProblem{
	ProblemEmpty, ProblemLength, ProblemCharset, ProblemChecksum, ProblemOrgChecksum,
	ProblemBirthDate, ProblemRegionCode, ProblemCategory, ProblemCountry, ProblemDate,
	ProblemBody, ProblemFormat, ProblemYear, ProblemWithdrawn, ProblemNotInForce, ProblemNumberingPlan,
}
