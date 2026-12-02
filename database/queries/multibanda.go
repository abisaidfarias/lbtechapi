package queries

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
)

func GetMultibandaByCompanyDeviceSoftwareOsVersion(
	companyID primitive.ObjectID,
	deviceID primitive.ObjectID,
	softwareVersion string,
	osVersion string,
) primitive.M {
	return primitive.M{
		"company":          companyID,
		"device":           deviceID,
		"software_version": softwareVersion,
		"os_version":       osVersion,
	}
}

func GetMultibandaByCompanyDeviceSoftwareOsVersionExcludingID(
	excludeID primitive.ObjectID,
	companyID primitive.ObjectID,
	deviceID primitive.ObjectID,
	softwareVersion string,
	osVersion string,
) primitive.M {
	filter := GetMultibandaByCompanyDeviceSoftwareOsVersion(companyID, deviceID, softwareVersion, osVersion)
	filter["_id"] = primitive.M{"$ne": excludeID}
	return filter
}

func GetMultibandaById(oid primitive.ObjectID) primitive.M {
	return primitive.M{"_id": oid}
}

func SetMultibandaRequestDelete(oid primitive.ObjectID, value bool) (primitive.M, primitive.D) {
	filter := primitive.M{"_id": oid}
	if !value {
		filter["request_delete"] = true
	}
	return filter, primitive.D{
		{Key: "$set", Value: primitive.D{
			{Key: "request_delete", Value: value},
		}},
	}
}

// SetMultibandaTestReportURL points the process at the PDF produced by the
// automatic report. It writes only that field so it can run after the report is
// generated without disturbing anything else the process holds.
func SetMultibandaTestReportURL(oid primitive.ObjectID, url string) (primitive.M, primitive.D) {
	return primitive.M{"_id": oid}, primitive.D{
		{Key: "$set", Value: primitive.D{
			{Key: "test_report_url", Value: url},
		}},
	}
}

// SetMultibandaReportDate records when the automatic report was first
// generated. The filter only matches while the date is unset, so a later
// generation can never move it.
func SetMultibandaReportDate(oid primitive.ObjectID, date time.Time) (primitive.M, primitive.D) {
	return primitive.M{"_id": oid, "report_date": nil}, primitive.D{
		{Key: "$set", Value: primitive.D{
			{Key: "report_date", Value: date.UTC()},
		}},
	}
}

// SetMultibandaReportAttachments mirrors TEST ENTRY attachment URLs onto the
// process document for the Multi-band documents modal.
func SetMultibandaReportAttachments(
	oid primitive.ObjectID,
	adbURL, adbName, bandURL, bandName string,
) (primitive.M, primitive.D) {
	return primitive.M{"_id": oid}, primitive.D{
		{Key: "$set", Value: primitive.D{
			{Key: "adb_info_url", Value: adbURL},
			{Key: "adb_info_original_file_name", Value: adbName},
			{Key: "band_validation_url", Value: bandURL},
			{Key: "band_validation_original_file_name", Value: bandName},
		}},
	}
}

func GetMultibandas(
	companies []primitive.ObjectID,
	brands []primitive.ObjectID,
	isInternal bool,
	companyID primitive.ObjectID,
) mongo.Pipeline {
	var preMatch bson.D
	var hasPreMatch bool

	if len(companies) > 0 && isInternal {
		preMatch = append(preMatch, primitive.E{
			Key:   "company",
			Value: bson.D{primitive.E{Key: "$in", Value: companies}},
		})
		hasPreMatch = true
	}
	if !isInternal {
		preMatch = append(preMatch, primitive.E{Key: "company", Value: companyID})
		hasPreMatch = true
	}
	if len(brands) > 0 {
		preMatch = append(preMatch, primitive.E{
			Key:   "brand",
			Value: bson.D{primitive.E{Key: "$in", Value: brands}},
		})
		hasPreMatch = true
	}
	if !isInternal {
		preMatch = append(preMatch, primitive.E{
			Key:   "request_delete",
			Value: bson.M{"$ne": true},
		})
		hasPreMatch = true
	}

	lookupStageDevice := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "devices"},
			primitive.E{Key: "localField", Value: "device"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "device"},
		}}}
	unwindStageDevice := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$device"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}
	lookupStageCompany := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "companies"},
			primitive.E{Key: "localField", Value: "company"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "company"},
		}}}
	unwindStageCompany := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$company"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}
	lookupStageBrand := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "brands"},
			primitive.E{Key: "localField", Value: "brand"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "brand"},
		}}}
	unwindStageBrand := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$brand"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}
	sort := SortByOngoingStatusThenPlanningDateDesc()

	pipeline := mongo.Pipeline{}
	if hasPreMatch {
		pipeline = append(pipeline, bson.D{primitive.E{Key: "$match", Value: preMatch}})
	}
	pipeline = append(pipeline,
		lookupStageDevice, unwindStageDevice,
		lookupStageCompany, unwindStageCompany,
		lookupStageBrand, unwindStageBrand,
	)
	pipeline = append(pipeline, automaticReportStatusStages()...)
	pipeline = append(pipeline, requesterLookupStages()...)
	pipeline = append(pipeline, sort)

	return pipeline
}

// requesterLookupStages resolves created_by into a requester_name string by
// joining the users collection. preserveNullAndEmptyArrays keeps records
// created before this field existed (requester_name comes back empty).
func requesterLookupStages() mongo.Pipeline {
	lookupRequester := bson.D{{Key: "$lookup", Value: bson.M{
		"from":         "users",
		"localField":   "created_by",
		"foreignField": "_id",
		"as":           "requester",
	}}}
	unwindRequester := bson.D{{Key: "$unwind", Value: bson.M{
		"path":                       "$requester",
		"preserveNullAndEmptyArrays": true,
	}}}
	addRequesterName := bson.D{{Key: "$addFields", Value: bson.M{
		"requester_name": bson.M{
			"$trim": bson.M{
				"input": bson.M{
					"$concat": bson.A{
						bson.M{"$ifNull": bson.A{"$requester.name", ""}},
						" ",
						bson.M{"$ifNull": bson.A{"$requester.lastName", ""}},
					},
				},
			},
		},
	}}}
	dropRequesterJoin := bson.D{{Key: "$project", Value: bson.M{
		"requester": 0,
	}}}

	return mongo.Pipeline{lookupRequester, unwindRequester, addRequesterName, dropRequesterJoin}
}

// automaticReportStatusStages projects the automatic report's status onto each
// multibanda as "report_status", so the list can tell apart a process that has
// already produced its generated PDF from one that has not.
//
// This is deliberately independent of test_report_url: that field holds the
// manually uploaded report from the previous flow, so an old record having it
// says nothing about the automatic report.
func automaticReportStatusStages() mongo.Pipeline {
	lookupReport := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "multibanda_reports"},
			primitive.E{Key: "localField", Value: "_id"},
			primitive.E{Key: "foreignField", Value: "multibanda"},
			primitive.E{Key: "as", Value: "automatic_report"},
		}}}

	// A multibanda has at most one report, so take the first match and leave
	// report_status null when there is none.
	addStatus := bson.D{
		primitive.E{Key: "$addFields", Value: bson.D{
			primitive.E{Key: "report_status", Value: bson.D{
				primitive.E{Key: "$ifNull", Value: bson.A{
					bson.D{primitive.E{Key: "$arrayElemAt", Value: bson.A{
						"$automatic_report.status", 0,
					}}},
					nil,
				}},
			}},
		}}}

	dropJoin := bson.D{
		primitive.E{Key: "$project", Value: bson.D{
			primitive.E{Key: "automatic_report", Value: 0},
		}}}

	return mongo.Pipeline{lookupReport, addStatus, dropJoin}
}

func GetMultibandaExpandedById(oid primitive.ObjectID) mongo.Pipeline {
	matchStage := bson.D{
		primitive.E{Key: "$match", Value: bson.D{
			primitive.E{Key: "_id", Value: oid},
		}}}

	lookupStageDevice := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "devices"},
			primitive.E{Key: "localField", Value: "device"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "device"},
		}}}
	unwindStageDevice := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$device"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}
	lookupStageCompany := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "companies"},
			primitive.E{Key: "localField", Value: "company"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "company"},
		}}}
	unwindStageCompany := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$company"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}
	lookupStageBrand := bson.D{
		primitive.E{Key: "$lookup", Value: bson.D{
			primitive.E{Key: "from", Value: "brands"},
			primitive.E{Key: "localField", Value: "brand"},
			primitive.E{Key: "foreignField", Value: "_id"},
			primitive.E{Key: "as", Value: "brand"},
		}}}
	unwindStageBrand := bson.D{
		primitive.E{Key: "$unwind", Value: bson.D{
			primitive.E{Key: "path", Value: "$brand"},
			primitive.E{Key: "preserveNullAndEmptyArrays", Value: true},
		}}}

	pipeline := mongo.Pipeline{
		matchStage,
		lookupStageDevice, unwindStageDevice,
		lookupStageCompany, unwindStageCompany,
		lookupStageBrand, unwindStageBrand,
	}
	return append(pipeline, requesterLookupStages()...)
}

func UpdateMultibanda(multibanda *models.Multibanda, oid primitive.ObjectID) (primitive.M, primitive.D) {
	filter := primitive.M{"_id": oid}
	update := primitive.D{
		{Key: "$set", Value: primitive.D{
			{Key: "company", Value: multibanda.Company},
			{Key: "device", Value: multibanda.Device},
			{Key: "brand", Value: multibanda.Brand},
			{Key: "software_version", Value: multibanda.SoftwareVersion},
			{Key: "hardware_version", Value: multibanda.HardwareVersion},
			{Key: "carrier", Value: multibanda.Carrier},
			{Key: "base_band_version", Value: multibanda.BaseBandVersion},
			{Key: "os_version", Value: multibanda.OsVersion},
			{Key: "os_version_view", Value: multibanda.OsVersionView},
			{Key: "type", Value: multibanda.Type},
			{Key: "evaluation_type", Value: multibanda.EvaluationType},
			{Key: "current_phase", Value: multibanda.CurrentPhase},
			{Key: "status", Value: multibanda.Status},
			{Key: "dashboard_phase", Value: multibanda.DashBoardPhase},
			{Key: "planning_date", Value: utils.NormalizeCalendarDateSantiago(multibanda.PlanningDate)},
			{Key: "sample_start_date", Value: utils.OptionalDateForBSONSantiago(multibanda.SampleStartDate)},
			{Key: "sample_end_date", Value: utils.OptionalDateForBSONSantiago(multibanda.SampleEndDate)},
			{Key: "test_start_date", Value: utils.OptionalDateForBSONSantiago(multibanda.TestStartDate)},
			{Key: "test_end_date", Value: utils.OptionalDateForBSONSantiago(multibanda.TestEndDate)},
			{Key: "under_start_date", Value: utils.OptionalDateForBSONSantiago(multibanda.UnderStartDate)},
			{Key: "under_end_date", Value: utils.OptionalDateForBSONSantiago(multibanda.UnderEndDate)},
			{Key: "completed_date", Value: utils.OptionalDateForBSONSantiago(multibanda.CompletedDate)},
			{Key: "test_report_url", Value: multibanda.TestReportUrl},
			{Key: "multiband_certificate_url", Value: multibanda.MultibandCertificateUrl},
			{Key: "subtel_certificate_number", Value: multibanda.SubtelCertificateNumber},
			{Key: "comment", Value: multibanda.Comment},
			{Key: "need_reflash", Value: multibanda.NeedReflash},
			{Key: "comments_reflash", Value: multibanda.CommentsReflash},
			{Key: "is_internal_project", Value: multibanda.IsInternalProject},
			{Key: "requires_testing", Value: multibanda.RequiresTesting},
			{Key: "phase_states", Value: multibanda.PhaseStates},
		}},
	}
	return filter, update
}

func UpdateMultibandaPhaseChange(multibanda *models.Multibanda, oid primitive.ObjectID) (primitive.M, primitive.D) {
	filter := primitive.M{
		"_id": oid,
	}
	update := primitive.D{
		{Key: "$set",
			Value: primitive.D{
				{Key: "current_phase", Value: multibanda.CurrentPhase},
				{Key: "status", Value: multibanda.Status},
				{Key: "software_version", Value: multibanda.SoftwareVersion},
				{Key: "hardware_version", Value: multibanda.HardwareVersion},
				{Key: "os_version", Value: multibanda.OsVersion},
				{Key: "os_version_view", Value: multibanda.OsVersionView},
				{Key: "planning_date", Value: multibanda.PlanningDate},
				{Key: "sample_start_date", Value: multibanda.SampleStartDate},
				{Key: "sample_end_date", Value: multibanda.SampleEndDate},
				{Key: "test_start_date", Value: utils.OptionalTimeForBSON(multibanda.TestStartDate)},
				{Key: "test_end_date", Value: utils.OptionalTimeForBSON(multibanda.TestEndDate)},
				{Key: "under_start_date", Value: utils.OptionalTimeForBSON(multibanda.UnderStartDate)},
				{Key: "under_end_date", Value: utils.OptionalTimeForBSON(multibanda.UnderEndDate)},
				{Key: "completed_date", Value: utils.OptionalTimeForBSON(multibanda.CompletedDate)},
				{Key: "test_report_url", Value: multibanda.TestReportUrl},
				{Key: "multiband_certificate_url", Value: multibanda.MultibandCertificateUrl},
				{Key: "subtel_certificate_number", Value: multibanda.SubtelCertificateNumber},
				{Key: "comment", Value: multibanda.Comment},
				{Key: "dashboard_phase", Value: multibanda.DashBoardPhase},
				{Key: "phase_states", Value: multibanda.PhaseStates},
			},
		},
	}
	return filter, update
}

func GetApprovedMultibandasByCompanyDeviceSoftwareVersion(
	companyID primitive.ObjectID,
	deviceID primitive.ObjectID,
	softwareVersion string,
	brands []primitive.ObjectID,
) mongo.Pipeline {
	preMatch := bson.D{
		{Key: "company", Value: companyID},
		{Key: "device", Value: deviceID},
		{Key: "software_version", Value: softwareVersion},
		{Key: "status", Value: enums.HomologationStatus_value["APPROVED"]},
		{Key: "request_delete", Value: bson.M{"$ne": true}},
	}
	if len(brands) > 0 {
		preMatch = append(preMatch, primitive.E{
			Key:   "brand",
			Value: bson.D{primitive.E{Key: "$in", Value: brands}},
		})
	}

	lookupStageDevice := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "devices"},
			{Key: "localField", Value: "device"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "device"},
		}},
	}
	unwindStageDevice := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$device"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}
	lookupStageCompany := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "companies"},
			{Key: "localField", Value: "company"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "company"},
		}},
	}
	unwindStageCompany := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$company"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}
	lookupStageBrand := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "brands"},
			{Key: "localField", Value: "brand"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "brand"},
		}},
	}
	unwindStageBrand := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$brand"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}

	return mongo.Pipeline{
		bson.D{{Key: "$match", Value: preMatch}},
		lookupStageDevice, unwindStageDevice,
		lookupStageCompany, unwindStageCompany,
		lookupStageBrand, unwindStageBrand,
	}
}
