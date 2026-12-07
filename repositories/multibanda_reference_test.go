package repositories

import (
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Reports of another device are ignored, the current request is excluded, and
// the first issue date decides.
func TestLastReportOfDevicePipeline(t *testing.T) {
	device, exclude := primitive.NewObjectID(), primitive.NewObjectID()
	p := lastReportOfDevicePipeline(device, exclude)
	if m := p[0][0].Value.(bson.M); m["status"] != "generated" || m["multibanda"].(bson.M)["$ne"] != exclude {
		t.Errorf("report match %v", m)
	}
	if m := p[3][0].Value.(bson.M); len(m) != 1 || m["mb.device"] != device {
		t.Errorf("device match %v", m)
	}
	date := p[4][0].Value.(bson.M)["report_date"].(bson.M)["$ifNull"].(bson.A)
	if date[0] != "$mb.report_date" || date[1] != "$generated_at" || p[5][0].Value.(bson.D)[0].Key != "report_date" {
		t.Errorf("order %v %v", date, p[5])
	}
}

func TestApprovalFromValidation(t *testing.T) {
	yes, id, at := true, primitive.NewObjectID(), time.Now()
	got := approvalFromValidation(id, models.SmrValidation{DecidedAt: &at, Log: []models.SmrValidationEntry{
		{Action: "approve", FMRadioFinal: &yes, StampFinal: "2g"}, {Action: "reject", StampFinal: "x"}}})
	if got == nil || got.MultibandaID != id || !got.DecidedAt.Equal(at) || got.StampCode != "2g" || !*got.FMRadio {
		t.Fatalf("%+v", got)
	}
	if approvalFromValidation(id, models.SmrValidation{}) != nil {
		t.Error("no approve entry")
	}
}
