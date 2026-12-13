package utils_test

import (
	"testing"

	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
)

// SMR and OS Upgrade (Cambios 11-Dic, point 5) are allowed where Maintenance is:
// after an approved homologation. Not as the first one, not after a rejection.
func TestValidateHomologationRequestNewApprovalTypes(t *testing.T) {
	approved := &responses.Homologation{Status: enums.HomologationStatus_value["APPROVED"]}
	rejected := &responses.Homologation{Status: enums.HomologationStatus_value["REJECTED"]}
	for _, name := range []string{"SMR", "OS_UPGRADE", "MAINTENANCE"} {
		req := &request.Homologation{Type: enums.HomologationType_value[name]}
		if ok, err := utils.ValidateHomologationRequest(approved, req); !ok {
			t.Errorf("%s after approved: rejected (%v)", name, err)
		}
		if ok, _ := utils.ValidateHomologationRequest(nil, req); ok {
			t.Errorf("%s as first homologation: accepted", name)
		}
		if ok, _ := utils.ValidateHomologationRequest(rejected, req); ok {
			t.Errorf("%s after rejected: accepted", name)
		}
	}
	if ok, _ := utils.ValidateHomologationRequest(approved, &request.Homologation{Type: enums.HomologationType_value["REGRESSION"]}); ok {
		t.Error("regression after approved: accepted")
	}
	if enums.HomologationType_key[3] != "SMR" || enums.HomologationType_key[4] != "OS Upgrade" {
		t.Errorf("labels: %q %q", enums.HomologationType_key[3], enums.HomologationType_key[4])
	}
}
