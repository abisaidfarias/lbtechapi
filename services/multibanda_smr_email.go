package services

import (
	"fmt"
	"log"
	"time"

	"github.com/abisaidfarias/lbtechapi/repositories"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"github.com/abisaidfarias/lbtechapi/utils/mapping"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Texts of the internal "validation required" email.
const (
	SmrPendingMainMessage = "A new SMR without testing request needs validation of FM Radio and the stamp. Any internal user can validate it in the platform. Requested on"
	SmrPendingBanner      = "Action required: validate FM Radio and Stamp type against the last issued report"
	SmrPendingGreeting    = "LB Testers team"
	SmrPendingActionLabel = "Validate in Platform"
	SmrNoPreviousReport   = "No previous report"
)

// Injection points so tests can check recipients and content without SMTP or
// a database.
var (
	smrInternalRecipients = func(companyID primitive.ObjectID) ([]string, bool) {
		return functions.GetEmails(true, companyID)
	}
	multibandaRecipients = func(companyID primitive.ObjectID, includeExternal bool) ([]string, bool) {
		return functions.GetNotificationEmails(companyID, includeExternal)
	}
	sendMultibandaEmail = func(to []string, subject string, data functions.MultibandaPhaseEmailData) error {
		return functions.SendMultibandaPhaseEmail(to, subject, data,
			utils.TEMPLATE_MULTIBANDA_PHASE_PATH, utils.LBOneTrackLogoPNG)
	}
)

// BuildSmrPendingEmail returns the subject and data of the pending email.
// lastReport is the last generated report of the device (nil when none) and
// reference the FM Radio and stamp to validate (nil or empty print "—").
func BuildSmrPendingEmail(
	m *responses.MultibandaExpanded, lastReport *repositories.SmrSourceReport,
	reference *multibandaReference,
) (string, functions.MultibandaPhaseEmailData) {
	notify := mapping.MultibandaResponseToMultibandaNotify(*m)
	data := functions.BuildMultibandaPhaseEmailData(&notify, m.Brand.Name, m.Device.TechnicalModel,
		m.Device.CommercialModel, m.Device.PlatformOs, m.Device.SarValue, m.RequesterName,
		SmrPendingMainMessage, false, "", utils.PHASE)
	data.HeaderTitle = "SMR without testing · validation required"
	data.ClientName = SmrPendingGreeting
	data.Banner = SmrPendingBanner
	data.ProcessType = functions.SmrNoTestingProcessType
	data.UpdatedByLabel = "Requested By"
	data.BaseReport = smrBaseReport(lastReport)
	// FM Radio and Stamp Type always show: the values to validate, blank when
	// there is no previous report or approval.
	details := functions.MultibandaReportEmailDetails{}
	if reference != nil {
		details.FMRadio = enums.ReportFMRadioFromDevice(reference.FMRadio)
		details.StampCode = reference.StampCode
	}
	functions.ApplyMultibandaReportEmailDetails(&data, details)
	requestedAt := time.Now()
	if m.CreatedDate != nil {
		requestedAt = *m.CreatedDate
	}
	data.NotificationDate = functions.FormatMultibandaEmailInstant(requestedAt)
	functions.ApplySkippedTestingDates(&data)
	data.ActionURL = functions.MultibandaRequestURL(m.ID.Hex())
	data.ActionLabel = SmrPendingActionLabel
	subject := fmt.Sprintf("Subject: SMR without testing - validation required · %s %s",
		m.Brand.Name, m.Device.CommercialModel)
	return subject, data
}

// smrBaseReport is "<approval type> · SW <sw> · issued dd/mm/yyyy".
func smrBaseReport(r *repositories.SmrSourceReport) string {
	if r == nil {
		return SmrNoPreviousReport
	}
	return fmt.Sprintf("%s · SW %s · issued %s", functions.FormatMultibandaTypeLabel(r.Type),
		r.SoftwareVersion, functions.FormatMultibandaEmailInstant(timeOrZero(r.ReportDate)))
}

// NotifySmrValidationPending emails every internal user that an SMR without
// testing waits for validation.
func (s *multibandaService) NotifySmrValidationPending(m *responses.MultibandaExpanded) {
	if m == nil {
		return
	}
	to, empty := smrInternalRecipients(m.Company.ID)
	if empty {
		log.Printf("smr pending validation email (%s) skipped: no internal recipients", m.ID.Hex())
		return
	}
	reference, lookupErr := resolveMultibandaReference(s.multibandaRepository, m.Device.ID, m.ID)
	var lastReport *repositories.SmrSourceReport
	if reference != nil {
		lastReport = reference.LastReport
	}
	subject, data := BuildSmrPendingEmail(m, lastReport, reference)
	if lookupErr != nil {
		// Send it anyway; the base report is unknown, not "none".
		log.Printf("smr pending validation email (%s): reference: %v", m.ID.Hex(), lookupErr)
		data.BaseReport = "—"
	}
	if err := sendMultibandaEmail(to, subject, data); err != nil {
		log.Printf("smr pending validation email (%s): %v", m.ID.Hex(), err)
	}
}
