// Command go-analyzer-no-grouped-parameters runs the nogroupedparameters
// analyzer. Run it on the pattern ./... to read the module's own packages,
// test files among them, and add -fix to write each fix in place.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-grouped-parameters/nogroupedparameters"
)

func main() {
	singlechecker.Main(nogroupedparameters.NewAnalyzer())
}
