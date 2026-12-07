package mapping

import (
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Updating a request created on 30/11 22:49 in Chile keeps 30/11.
func TestMultibandaUpdateKeepsChileanDay(t *testing.T) {
	at := time.Date(2026, 12, 1, 1, 49, 0, 0, time.UTC)
	m := MultibandaRequestToMultibandaUpdate(&request.Multibanda{PlanningDate: at, SampleStartDate: &at},
		primitive.NilObjectID, primitive.NilObjectID, primitive.NilObjectID)
	want := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	if !m.PlanningDate.Equal(want) || !m.SampleStartDate.Equal(want) {
		t.Fatalf("%v %v", m.PlanningDate, m.SampleStartDate)
	}
}

// Not sending sar_reference leaves the key out of $set; "" clears it.
func TestDeviceSarReferenceNotWiped(t *testing.T) {
	has := func(v *string) (interface{}, bool) {
		raw, err := bson.Marshal(DeviceRequestToDevice(&request.Device{SarReference: v}))
		if err != nil {
			t.Fatal(err)
		}
		var m bson.M
		_ = bson.Unmarshal(raw, &m)
		x, ok := m["sar_reference"]
		return x, ok
	}
	if _, ok := has(nil); ok {
		t.Error("nil must keep the stored value")
	}
	for _, v := range []string{"", "1g", "10g"} {
		v := v
		if x, ok := has(&v); !ok || x != v {
			t.Errorf("%q stored as %v (%v)", v, x, ok)
		}
	}
	ten := "10g"
	if DeviceToDeviceResponse(&models.Device{SarReference: &ten}).SarReference != "10g" {
		t.Error("create response without sar_reference")
	}
	if MultibandaResponseToMultibandaNotify(responses.MultibandaExpanded{
		Device: responses.Device{SarReference: ten}}).SarReference != ten {
		t.Error("emails need the reference")
	}
}
