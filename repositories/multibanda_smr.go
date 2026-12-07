package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SmrSourceReport is a generated report with the request it belongs to.
// ReportDate (first issue) is the timestamp used to compare references;
// generated_at moves on every regeneration and is only its fallback.
type SmrSourceReport struct {
	ReportID        primitive.ObjectID `bson:"report_id"`
	MultibandaID    primitive.ObjectID `bson:"multibanda_id"`
	Type            string             `bson:"type"`
	SoftwareVersion string             `bson:"software_version"`
	ReportURL       string             `bson:"report_url"`
	ReportDate      *time.Time         `bson:"report_date"`
	FMRadio         string             `bson:"fm_radio"`
	StampCode       string             `bson:"stamp_code"`
}

// SmrSourceApproval is an approved SMR without testing with its final values.
type SmrSourceApproval struct {
	MultibandaID primitive.ObjectID
	DecidedAt    time.Time
	FMRadio      *bool
	StampCode    string
}

// ApplySmrDecision atomically sets the decision fields and appends the audit
// entry, only while the validation is still pending (so two people deciding
// at the same time cannot both win). It returns false when it was no longer
// pending.
func (r *multibandaRepository) ApplySmrDecision(
	id primitive.ObjectID, set primitive.M, entry models.SmrValidationEntry,
) (bool, error) {
	res, err := multibandaCollection.UpdateOne(context.TODO(),
		bson.M{"_id": id, "smr_validation.status": models.SmrValidationPending},
		bson.M{"$set": set, "$push": bson.M{"smr_validation.log": entry}},
	)
	if err != nil {
		return false, err
	}
	return res.MatchedCount > 0, nil
}

// SetSmrValidation replaces the validation (nil removes it).
func (r *multibandaRepository) SetSmrValidation(id primitive.ObjectID, v *models.SmrValidation) error {
	update := bson.M{"$unset": bson.M{"smr_validation": ""}}
	if v != nil {
		update = bson.M{"$set": bson.M{"smr_validation": v}}
	}
	_, err := multibandaCollection.UpdateOne(context.TODO(), bson.M{"_id": id}, update)
	return err
}

// LastGeneratedReportOfDevice finds the most recent generated report among the
// requests (of any type) of that same device, excluding one request.
func (r *multibandaRepository) LastGeneratedReportOfDevice(
	device, exclude primitive.ObjectID,
) (*SmrSourceReport, error) {
	if device.IsZero() {
		return nil, nil
	}
	return findSourceReport(lastReportOfDevicePipeline(device, exclude))
}

// GeneratedReportOf returns the generated report of a request, or nil.
func (r *multibandaRepository) GeneratedReportOf(multibanda primitive.ObjectID) (*SmrSourceReport, error) {
	return findSourceReport(sourceReportPipeline(
		bson.M{"status": enums.MultibandaReportStatusGenerated, "multibanda": multibanda}, bson.M{}))
}

func lastReportOfDevicePipeline(device, exclude primitive.ObjectID) mongo.Pipeline {
	return sourceReportPipeline(
		bson.M{"status": enums.MultibandaReportStatusGenerated, "multibanda": bson.M{"$ne": exclude}},
		bson.M{"mb.device": device},
	)
}

func sourceReportPipeline(reportMatch, requestMatch bson.M) mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: "$match", Value: reportMatch}},
		{{Key: "$lookup", Value: bson.M{
			"from": "multibandas", "localField": "multibanda", "foreignField": "_id", "as": "mb",
		}}},
		{{Key: "$unwind", Value: "$mb"}},
		{{Key: "$match", Value: requestMatch}},
		{{Key: "$project", Value: bson.M{
			"report_id":        "$_id",
			"multibanda_id":    "$mb._id",
			"type":             "$mb.type",
			"software_version": bson.M{"$ifNull": bson.A{"$mb.software_version", ""}},
			"report_url":       bson.M{"$ifNull": bson.A{"$report_url", ""}},
			"report_date":      bson.M{"$ifNull": bson.A{"$mb.report_date", "$generated_at"}},
			"fm_radio":         bson.M{"$ifNull": bson.A{"$device_info.fm_radio", ""}},
			"stamp_code":       bson.M{"$ifNull": bson.A{"$device_info.stamp_code", ""}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "report_date", Value: -1}, {Key: "report_id", Value: -1}}}},
		{{Key: "$limit", Value: 1}},
	}
}

func findSourceReport(pipeline mongo.Pipeline) (*SmrSourceReport, error) {
	cur, err := multibandaReportCollection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}
	var rows []SmrSourceReport
	if err := cur.All(context.TODO(), &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

// LastSmrApprovalOfDevice finds the last approved SMR without testing of that
// same device, excluding one request.
func (r *multibandaRepository) LastSmrApprovalOfDevice(
	device, exclude primitive.ObjectID,
) (*SmrSourceApproval, error) {
	if device.IsZero() {
		return nil, nil
	}
	return findSmrApproval(bson.M{"device": device, "_id": bson.M{"$ne": exclude}})
}

// SmrApprovalOf returns the approval of a request, or nil.
func (r *multibandaRepository) SmrApprovalOf(multibanda primitive.ObjectID) (*SmrSourceApproval, error) {
	return findSmrApproval(bson.M{"_id": multibanda})
}

func findSmrApproval(filter bson.M) (*SmrSourceApproval, error) {
	filter["smr_validation.status"] = models.SmrValidationApproved
	var doc struct {
		ID         primitive.ObjectID   `bson:"_id"`
		Validation models.SmrValidation `bson:"smr_validation"`
	}
	err := multibandaCollection.FindOne(context.TODO(), filter, options.FindOne().
		SetSort(bson.D{{Key: "smr_validation.decided_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetProjection(bson.M{"smr_validation": 1})).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return approvalFromValidation(doc.ID, doc.Validation), nil
}

// approvalFromValidation reads the final values of the last approve entry.
func approvalFromValidation(id primitive.ObjectID, v models.SmrValidation) *SmrSourceApproval {
	for i := len(v.Log) - 1; i >= 0; i-- {
		e := v.Log[i]
		if e.Action != "approve" {
			continue
		}
		out := &SmrSourceApproval{MultibandaID: id, DecidedAt: e.At, FMRadio: e.FMRadioFinal, StampCode: e.StampFinal}
		if v.DecidedAt != nil {
			out.DecidedAt = *v.DecidedAt
		}
		return out
	}
	return nil
}

// SetCommunicationRadio updates only the device's FM Radio flag.
func (r *deviceRepository) SetCommunicationRadio(id primitive.ObjectID, value bool) error {
	res, err := deviceCollection.UpdateOne(context.TODO(), bson.M{"_id": id},
		bson.M{"$set": bson.M{"communication_radio": value}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("device not found")
	}
	return nil
}
