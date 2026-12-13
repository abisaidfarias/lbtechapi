package functions

import (
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
)

func TestGuardTestEndNeedsReport(t *testing.T) {
	now := time.Now()
	no := false
	yes := true
	cases := []struct {
		name     string
		newEnd   *time.Time
		existing *responses.MultibandaExpanded
		blocked  bool
	}{
		{"no date sent", nil, &responses.MultibandaExpanded{}, false},
		{"zero date sent", &time.Time{}, &responses.MultibandaExpanded{}, false},
		{"first date without report", &now, &responses.MultibandaExpanded{}, true},
		{"first date with report", &now, &responses.MultibandaExpanded{TestReportUrl: "https://x/r.pdf"}, false},
		{"blank report url", &now, &responses.MultibandaExpanded{TestReportUrl: "  "}, true},
		{"date already set", &now, &responses.MultibandaExpanded{TestEndDate: &now}, false},
		{"SMR without testing", &now, &responses.MultibandaExpanded{RequiresTesting: &no}, false},
		{"SMR requiring testing", &now, &responses.MultibandaExpanded{RequiresTesting: &yes}, true},
	}
	for _, c := range cases {
		err := GuardTestEndNeedsReport(c.newEnd, c.existing)
		if c.blocked != (err != nil) {
			t.Fatalf("%s: blocked=%v, err=%v", c.name, c.blocked, err)
		}
		if err != nil && !utils.IsValidationError(err) {
			t.Fatalf("%s: expected validation error, got %v", c.name, err)
		}
	}
}
