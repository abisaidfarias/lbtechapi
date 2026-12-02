package services

import (
	"testing"

	"github.com/abisaidfarias/lbtechapi/models"
)

var imeiD = luhnIMEI("35693803564383")

// A stored S/N cannot come back with other IMEIs (any spelling).
func TestUploadSerialInUse(t *testing.T) {
	s, repo := newValidatorForTest(true)
	first, err := s.UploadBatch("u", "a.csv", uploadCSV(imeiA+";Dual-1;2", imeiB+";dual-1;2"))
	if err != nil || first.Batch == nil || first.Batch.Total != 2 {
		t.Fatalf("mixed case S/N is one device: %+v %v", first, err)
	}
	if repo.records[imeiB].Serial != "Dual-1" {
		t.Errorf("serial spelling not unified: %q", repo.records[imeiB].Serial)
	}
	for _, status := range []string{"ready", "registered"} {
		res, err := s.UploadBatch("u", "b.csv", uploadCSV(imeiC+"; DUAL-1 ;2", imeiD+";DUAL-1;2"))
		if err != nil {
			t.Fatal(err)
		}
		if res.Batch != nil || res.Summary.SerialInUse != 2 || res.Summary.DeviceIncomplete != 0 || res.Summary.Invalid != 2 {
			t.Fatalf("summary %+v", res.Summary)
		}
		for _, inv := range res.Invalid {
			if inv.Reason != "serial_in_use" || inv.BatchCode != first.Batch.Code || inv.Status != status || inv.Detail == "" {
				t.Errorf("invalid %+v", inv)
			}
		}
		if _, err := s.RegisterBatch("u", first.Batch.ID); err != nil {
			t.Fatal(err)
		}
	}
	// Exactly the same IMEIs: today's result.
	res, err := s.UploadBatch("u", "c.csv", uploadCSV(imeiA+";Dual-1;2", imeiB+";Dual-1;2"))
	if err != nil || res.Summary.AlreadyRegistered != 2 || res.Summary.Invalid != 0 {
		t.Fatalf("same IMEIs: %+v %v", res.Summary, err)
	}
	// One stored, one new: the stored one is reported as such.
	res, _ = s.UploadBatch("u", "d.csv", uploadCSV(imeiA+";Dual-1;2", imeiC+";Dual-1;2"))
	if res.Summary.AlreadyRegistered != 1 || res.Summary.SerialInUse != 1 || res.Invalid[0].Value != imeiC {
		t.Fatalf("mixed: %+v", res)
	}
	// Own errors keep their reason.
	res, _ = s.UploadBatch("u", "e.csv", uploadCSV("123;Dual-1;2", imeiC+";Dual-1;2", imeiD+";DUAL-1;3"))
	for _, inv := range res.Invalid {
		if inv.Reason == "serial_in_use" || inv.BatchCode != "" {
			t.Errorf("own reason lost: %+v", inv)
		}
	}
	// Other devices of the file are still saved.
	res, _ = s.UploadBatch("u", "f.csv", uploadCSV(imeiC+";Dual-1;1", imeiD+";OTHER;1"))
	if res.Batch == nil || res.Batch.Total != 1 || res.Summary.SerialInUse != 1 {
		t.Fatalf("partial: %+v", res)
	}
}

// Two uploads of the same new S/N with different IMEIs: one wins.
func TestUploadSerialRace(t *testing.T) {
	s, repo := newValidatorForTest(true)
	other, _ := newValidatorForTest(true)
	other.repo = repo
	var winner string
	repo.beforeInsert = func() {
		res, err := other.UploadBatch("u", "w.csv", uploadCSV(imeiC+";DUAL-1;2", imeiD+";DUAL-1;2"))
		if err != nil || res.Batch == nil {
			t.Fatalf("winner: %+v %v", res, err)
		}
		winner = res.Batch.Code
	}
	res, err := s.UploadBatch("u", "l.csv", uploadCSV(imeiA+";dual-1;2", imeiB+";dual-1;2"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Batch != nil || len(repo.records) != 2 || len(repo.batches) != 1 || res.Summary.SerialInUse != 2 {
		t.Fatalf("loser: %+v records=%d batches=%d", res, len(repo.records), len(repo.batches))
	}
	for _, inv := range res.Invalid {
		if inv.BatchCode != winner || inv.Status != models.ImeiValidatorStatusReady {
			t.Errorf("invalid %+v", inv)
		}
	}
}
