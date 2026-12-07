package mapping

import (
	"strings"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func MultibandaRequestToMultibanda(
	multibanda *request.Multibanda,
	companyID primitive.ObjectID,
	deviceID primitive.ObjectID,
	brandID primitive.ObjectID,
) *models.Multibanda {
	return &models.Multibanda{
		Company:           companyID,
		Device:            deviceID,
		Brand:             brandID,
		SoftwareVersion:   multibanda.SoftwareVersion,
		HardwareVersion:   multibanda.HardwareVersion,
		Carrier:           normalizeOptionalMultibandaText(multibanda.Carrier),
		BaseBandVersion:   normalizeOptionalMultibandaText(multibanda.BaseBandVersion),
		OsVersion:         multibanda.OsVersion,
		OsVersionView:     multibanda.OsVersionView,
		Type:              multibanda.Type,
		EvaluationType:    append([]string(nil), multibanda.EvaluationType...),
		CurrentPhase:      enums.MultibandaPhasePlanning,
		PlanningDate:            multibanda.PlanningDate,
		SampleStartDate:         nil,
		SampleEndDate:           nil,
		TestReportUrl:           multibanda.TestReportUrl,
		MultibandCertificateUrl: multibanda.MultibandCertificateUrl,
		Comment:                 multibanda.Comment,
		NeedReflash:             multibanda.NeedReflash,
		CommentsReflash:         strings.TrimSpace(multibanda.CommentsReflash),
		RequestDelete:           false,
		Status:                  enums.HomologationStatus_value["IN_PROGRESS"],
		DashBoardPhase:    enums.MultibandaPhasePlanning,
		IsInternalProject: false,
		CreatedDate:       time.Now(),
	}
}

func MultibandaRequestToMultibandaUpdate(
	multibanda *request.Multibanda,
	companyID primitive.ObjectID,
	deviceID primitive.ObjectID,
	brandID primitive.ObjectID,
) *models.Multibanda {
	commentsReflash := ""
	if multibanda.NeedReflash {
		commentsReflash = strings.TrimSpace(multibanda.CommentsReflash)
	}

	return &models.Multibanda{
		Company:                 companyID,
		Device:                  deviceID,
		Brand:                   brandID,
		SoftwareVersion:         strings.TrimSpace(multibanda.SoftwareVersion),
		HardwareVersion:           multibanda.HardwareVersion,
		Carrier:                   normalizeOptionalMultibandaText(multibanda.Carrier),
		BaseBandVersion:           normalizeOptionalMultibandaText(multibanda.BaseBandVersion),
		OsVersion:                 strings.TrimSpace(multibanda.OsVersion),
		OsVersionView:             multibanda.OsVersionView,
		Type:                      multibanda.Type,
		EvaluationType:            append([]string(nil), multibanda.EvaluationType...),
		CurrentPhase:              multibanda.CurrentPhase,
		Status:                    multibanda.Status,
		PlanningDate:              utils.NormalizeCalendarDateSantiago(multibanda.PlanningDate),
		SampleStartDate:           utils.NormalizeOptionalCalendarDateSantiago(multibanda.SampleStartDate),
		SampleEndDate:             utils.NormalizeOptionalCalendarDateSantiago(multibanda.SampleEndDate),
		TestStartDate:             utils.TimePtrOrNil(utils.NormalizeCalendarDateSantiago(multibanda.TestStartDate)),
		TestEndDate:               utils.TimePtrOrNil(utils.NormalizeCalendarDateSantiago(multibanda.TestEndDate)),
		UnderStartDate:            utils.TimePtrOrNil(utils.NormalizeCalendarDateSantiago(multibanda.UnderStartDate)),
		UnderEndDate:              utils.TimePtrOrNil(utils.NormalizeCalendarDateSantiago(multibanda.UnderEndDate)),
		CompletedDate:             utils.TimePtrOrNil(utils.NormalizeCalendarDateSantiago(multibanda.CompletedDate)),
		TestReportUrl:             multibanda.TestReportUrl,
		MultibandCertificateUrl:   multibanda.MultibandCertificateUrl,
		SubtelCertificateNumber:   multibanda.SubtelCertificateNumber,
		Comment:                   multibanda.Comment,
		NeedReflash:               multibanda.NeedReflash,
		CommentsReflash:           commentsReflash,
		IsInternalProject:         multibanda.IsInternalProject,
	}
}

func MultibandaRequestToMultibandaResume(multibanda *request.MultibandaResume) *models.Multibanda {
	return &models.Multibanda{
		SoftwareVersion:   multibanda.SoftwareVersion,
		HardwareVersion:   multibanda.HardwareVersion,
		OsVersion:         multibanda.OsVersion,
		OsVersionView:     multibanda.OsVersionView,
		CurrentPhase:      multibanda.CurrentPhase,
		PlanningDate:      multibanda.PlanningDate,
		SampleStartDate:   timeToOptionalPtr(multibanda.SampleStartDate),
		SampleEndDate:     timeToOptionalPtr(multibanda.SampleEndDate),
		TestStartDate:     utils.TimePtrOrNil(multibanda.TestStartDate),
		TestEndDate:       utils.TimePtrOrNil(multibanda.TestEndDate),
		UnderStartDate:    utils.TimePtrOrNil(multibanda.UnderStartDate),
		UnderEndDate:      utils.TimePtrOrNil(multibanda.UnderEndDate),
		CompletedDate:           utils.TimePtrOrNil(multibanda.CompletedDate),
		Status:                  multibanda.Status,
		SubtelCertificateNumber: multibanda.SubtelCertificateNumber,
		TestReportUrl:           multibanda.TestReportUrl,
		MultibandCertificateUrl: multibanda.MultibandCertificateUrl,
		Comment:                 multibanda.Comment,
		IsInternalProject:       multibanda.IsInternalProject,
	}
}

func MultibandaResponseToMultibandaNotify(multibanda responses.MultibandaExpanded) request.MultibandaNotify {
	return request.MultibandaNotify{
		ID:                      multibanda.ID.Hex(),
		SarReference:            multibanda.Device.SarReference,
		Company:                 multibanda.Company.ID.Hex(),
		CompanyName:             multibanda.Company.Name,
		Device:                  multibanda.Device.ID.Hex(),
		Brand:                   multibanda.Brand.ID.Hex(),
		SoftwareVersion:         multibanda.SoftwareVersion,
		HardwareVersion:         multibanda.HardwareVersion,
		OsVersion:               multibanda.OsVersion,
		OsVersionView:           multibanda.OsVersionView,
		Type:                    multibanda.Type,
		EvaluationType:          append([]string(nil), multibanda.EvaluationType...),
		CurrentPhase:            multibanda.CurrentPhase,
		PlanningDate:            derefTime(multibanda.PlanningDate),
		SampleStartDate:         derefTime(multibanda.SampleStartDate),
		SampleEndDate:           derefTime(multibanda.SampleEndDate),
		TestStartDate:           derefTime(multibanda.TestStartDate),
		TestEndDate:             derefTime(multibanda.TestEndDate),
		UnderStartDate:          derefTime(multibanda.UnderStartDate),
		UnderEndDate:            derefTime(multibanda.UnderEndDate),
		CompletedDate:           derefTime(multibanda.CompletedDate),
		Status:                  multibanda.Status,
		SubtelCertificateNumber: multibanda.SubtelCertificateNumber,
		TestReportUrl:           multibanda.TestReportUrl,
		MultibandCertificateUrl: multibanda.MultibandCertificateUrl,
		NeedReflash:             multibanda.NeedReflash,
		CommentsReflash:         multibanda.CommentsReflash,
		IsInternalProject:       multibanda.IsInternalProject,
		RequiresTesting:         multibanda.RequiresTesting,
		DeviceFMRadio:           multibanda.Device.CommunicationRadio,
	}
}

func timeToOptionalPtr(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

func derefTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}

func normalizeOptionalMultibandaText(value string) string {
	return strings.TrimSpace(value)
}

// PreserveMultibandaTestReportURL keeps the stored test report link when the
// caller does not send one.
//
// Both update paths build the model from the request alone and write every
// field with $set, so a client that omits test_report_url would blank it. The
// frontend normally echoes back the value it loaded, which is why the manually
// uploaded report survives; but the automatic report writes this field on the
// server at generation time, so any client holding a copy loaded before that
// would echo an empty string and undo it.
//
// Nothing clears this field deliberately — removing a document only clears the
// file picker — so treating empty as "unchanged" loses no legitimate operation.
func PreserveMultibandaTestReportURL(multibanda *models.Multibanda, existingURL string) {
	if multibanda == nil {
		return
	}
	if strings.TrimSpace(multibanda.TestReportUrl) == "" {
		multibanda.TestReportUrl = existingURL
	}
}
