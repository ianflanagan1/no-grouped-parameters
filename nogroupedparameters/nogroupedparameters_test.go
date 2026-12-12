package nogroupedparameters_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-grouped-parameters/nogroupedparameters"
)

// Fixtures live under testdata/src at dotted import paths. Each .golden file
// holds its fixture as the analyzer's fixes leave it.

func TestNamesSharingOneWrittenTypeAreReportedAndFixedByWritingTheTypeAfterEachName(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), nogroupedparameters.NewAnalyzer(), "example.com/grouped")
}

// The analyzer runs on each edit with its fixes applied silently, so a report
// without a fix would be dropped there unseen.
func TestEveryReportCarriesAFix(t *testing.T) {
	results := analysistest.Run(t, analysistest.TestData(), nogroupedparameters.NewAnalyzer(), "example.com/grouped")
	reports := 0
	for _, result := range results {
		for _, diagnostic := range result.Diagnostics {
			reports++
			if len(diagnostic.SuggestedFixes) != 1 {
				t.Errorf("%s: %q carries %d fixes, want 1",
					result.Pass.Fset.Position(diagnostic.Pos), diagnostic.Message, len(diagnostic.SuggestedFixes))
			}
		}
	}
	if reports == 0 {
		t.Error("the fixture gave no reports to check")
	}
}

func TestEachNameWithItsOwnTypeUnnamedParametersAndStructFieldsPass(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nogroupedparameters.NewAnalyzer(), "example.com/split")
}

func TestAGeneratedFileIsPassedOver(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nogroupedparameters.NewAnalyzer(), "example.com/generated")
}
