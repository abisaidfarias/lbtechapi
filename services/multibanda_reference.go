package services

import (
	"log"
	"time"

	"github.com/abisaidfarias/lbtechapi/repositories"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Origins of a Multi-band reference.
const (
	ReferenceFromReport      = "report"
	ReferenceFromSmrApproval = "smr_approval"
	ReferenceNone            = "none"
)

// multibandaReferenceRepo is what the resolver reads.
type multibandaReferenceRepo interface {
	LastGeneratedReportOfDevice(device, exclude primitive.ObjectID) (*repositories.SmrSourceReport, error)
	LastSmrApprovalOfDevice(device, exclude primitive.ObjectID) (*repositories.SmrSourceApproval, error)
	GeneratedReportOf(multibanda primitive.ObjectID) (*repositories.SmrSourceReport, error)
	SmrApprovalOf(multibanda primitive.ObjectID) (*repositories.SmrSourceApproval, error)
}

// multibandaReference is the last known FM Radio and stamp of a device.
type multibandaReference struct {
	Source       string
	Date         *time.Time
	FMRadio      *bool
	StampCode    string
	ReportID     primitive.ObjectID
	MultibandaID primitive.ObjectID
	// LastReport is the last generated report even when Source is the approval.
	LastReport *repositories.SmrSourceReport
}

// resolveMultibandaReference takes FM Radio and the stamp from the last
// generated report or the last approved SMR without testing of the same
// device, whichever is more recent, as a whole. A tie goes to the report.
func resolveMultibandaReference(
	repo multibandaReferenceRepo, device, exclude primitive.ObjectID,
) (*multibandaReference, error) {
	report, err := repo.LastGeneratedReportOfDevice(device, exclude)
	if err != nil {
		return nil, err
	}
	approval, err := repo.LastSmrApprovalOfDevice(device, exclude)
	if err != nil {
		return nil, err
	}
	return newestMultibandaReference(report, approval), nil
}

func newestMultibandaReference(
	report *repositories.SmrSourceReport, approval *repositories.SmrSourceApproval,
) *multibandaReference {
	ref := &multibandaReference{Source: ReferenceNone, LastReport: report}
	switch {
	case approval != nil && (report == nil || approval.DecidedAt.After(timeOrZero(report.ReportDate))):
		at := approval.DecidedAt
		ref.Source = ReferenceFromSmrApproval
		ref.Date = &at
		ref.FMRadio = copyBool(approval.FMRadio)
		ref.StampCode = approval.StampCode
		ref.MultibandaID = approval.MultibandaID
	case report != nil:
		ref.Source = ReferenceFromReport
		ref.Date = report.ReportDate
		ref.FMRadio = reportFMRadioBool(report.FMRadio)
		ref.StampCode = report.StampCode
		ref.ReportID = report.ReportID
		ref.MultibandaID = report.MultibandaID
	}
	return ref
}

// reportFMRadioBool: "N/A" and empty are unknown (nil).
func reportFMRadioBool(value string) *bool {
	var v bool
	switch value {
	case enums.ReportFMRadioSupported:
		v = true
	case enums.ReportFMRadioNotSupported:
	default:
		return nil
	}
	return &v
}

// underEvaluationDetails are the FM Radio and stamp of the Under evaluation
// email: this request's generated report, else its own SMR approval, else the
// device's reference, else "—". A lookup failure never stops the email.
func underEvaluationDetails(
	repo multibandaReferenceRepo, multibanda, device primitive.ObjectID,
) functions.MultibandaReportEmailDetails {
	if report, err := repo.GeneratedReportOf(multibanda); err != nil {
		log.Printf("under evaluation email (%s): own report: %v", multibanda.Hex(), err)
	} else if report != nil {
		return functions.MultibandaReportEmailDetails{FMRadio: report.FMRadio, StampCode: report.StampCode}
	}
	if own, err := repo.SmrApprovalOf(multibanda); err != nil {
		log.Printf("under evaluation email (%s): own approval: %v", multibanda.Hex(), err)
	} else if own != nil {
		return functions.MultibandaReportEmailDetails{
			FMRadio: enums.ReportFMRadioFromDevice(own.FMRadio), StampCode: own.StampCode}
	}
	ref, err := resolveMultibandaReference(repo, device, multibanda)
	if err != nil {
		log.Printf("under evaluation email (%s): reference: %v", multibanda.Hex(), err)
		return functions.MultibandaReportEmailDetails{}
	}
	return functions.MultibandaReportEmailDetails{
		FMRadio: enums.ReportFMRadioFromDevice(ref.FMRadio), StampCode: ref.StampCode}
}

func timeOrZero(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
