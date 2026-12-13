package functions

import (
	"strings"
	"time"

	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
)

// ErrTestEndNeedsReport is shown to the tester as is (Cambios 11-Dic, point 4).
const ErrTestEndNeedsReport = "the Testing end date cannot be set until the Test Report is generated"

// GuardTestEndNeedsReport blocks setting the Testing end date (which moves the
// process to Under Evaluation) while there is no Test Report, except for an SMR
// without testing, which has no report. Only the first time the date is set: a
// process that already has it (older records included) is not blocked when
// edited. Generating the report always fills test_report_url, so that field
// tells whether there is one (it also holds the manual report of the old flow).
func GuardTestEndNeedsReport(newTestEnd *time.Time, existing *responses.MultibandaExpanded) error {
	if existing == nil || newTestEnd == nil || newTestEnd.IsZero() {
		return nil
	}
	if existing.TestEndDate != nil && !existing.TestEndDate.IsZero() {
		return nil
	}
	if IsSmrWithoutTesting(existing.RequiresTesting) {
		return nil
	}
	if strings.TrimSpace(existing.TestReportUrl) != "" {
		return nil
	}
	return utils.NewValidationError(ErrTestEndNeedsReport)
}
