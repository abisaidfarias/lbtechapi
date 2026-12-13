package services

import (
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ---- stubs ----

type stubReportRepo struct {
	report      *models.MultibandaReport
	markedURL   string
	upsertCalls int
}

func (s *stubReportRepo) GetByMultibanda(primitive.ObjectID) (*models.MultibandaReport, error) {
	return s.report, nil
}

func (s *stubReportRepo) Upsert(r *models.MultibandaReport) error {
	s.upsertCalls++
	s.report = r
	return nil
}

func (s *stubReportRepo) MarkGenerated(_ primitive.ObjectID, url, _ string, _ time.Time) error {
	s.markedURL = url
	return nil
}

type stubMultibandaRepo struct {
	multibanda *responses.MultibandaExpanded
	// linkedURL records what Generate wrote back onto the process.
	linkedURL string
	linkCalls int
	linkErr   error
	// reportDates records every first-generation date Generate stored.
	reportDates []time.Time
}

func (s *stubMultibandaRepo) SetReportDate(_ primitive.ObjectID, date time.Time) error {
	s.reportDates = append(s.reportDates, date)
	return nil
}

func (s *stubMultibandaRepo) GetByIdExpanded(primitive.ObjectID) (*responses.MultibandaExpanded, error) {
	return s.multibanda, nil
}

func (s *stubMultibandaRepo) SetTestReportURL(_ primitive.ObjectID, url string) error {
	s.linkCalls++
	if s.linkErr != nil {
		return s.linkErr
	}
	s.linkedURL = url
	return nil
}

func (s *stubMultibandaRepo) SetReportAttachments(_ primitive.ObjectID, _, _, _, _ string) error {
	return nil
}

// stubNotifier counts the "report available" emails Generate asks for.
type stubNotifier struct {
	calls   int
	details functions.MultibandaReportEmailDetails
}

func (s *stubNotifier) NotifyReportGenerated(_ primitive.ObjectID, _ string, d functions.MultibandaReportEmailDetails) {
	s.calls++
	s.details = d
}

type stubDeviceRepo struct{}

func (stubDeviceRepo) GetById(string) (*responses.Device, error) { return &responses.Device{}, nil }

type stubUserRepo struct{ user *responses.User }

func (s stubUserRepo) GetByID(string) (*responses.User, error) { return s.user, nil }

// stubStorage returns a fixed URL so the test can assert the exact value that
// travels from the upload to the multibanda.
type stubStorage struct{ url string }

func (s stubStorage) UploadFileWithKeyAndName([]byte, string, string) (string, error) {
	return s.url, nil
}

// The report only uploads through UploadFileWithKeyAndName; the rest of the
// interface is here to satisfy it.
func (s stubStorage) UploadFile([]byte) (string, error) { return s.url, nil }

func (s stubStorage) UploadUserFile([]byte, string) (responses.UploadFileResponse, error) {
	return responses.UploadFileResponse{}, nil
}

func (s stubStorage) UploadAnyFile([]byte, string) (responses.UploadFileResponse, error) {
	return responses.UploadFileResponse{}, nil
}

func (s stubStorage) UploadFileWithKey([]byte, string) (string, error) { return s.url, nil }

func (stubStorage) DeletePublicFile(string) error { return nil }

// ---- fixtures ----

const testMultibandaHex = "652f1c2b8f1a4b0012a3d4e5"

// buildGeneratableReport fills every cell the generation validator demands for
// an SMR process: that type carries Device Information, SAE and FM Radio but
// not SIMLOCK or Multi-band, which keeps the fixture to the essentials.
func buildGeneratableReport() *request.MultibandaReportSave {
	testDate := time.Date(2026, 8, 28, 0, 0, 0, 0, time.UTC)

	req := &request.MultibandaReportSave{
		DeviceInfo: request.MultibandaReportDeviceInfo{
			CBSPackage:             "com.samsung.cmas 14.0.02",
			GooglePlaySystemUpdate: "01-may-2026",
			PreferredNetwork:       enums.ReportPreferredNetworkOptions[0],
			FMRadio:                enums.ReportFMRadioNotSupported,
			TestDate:               &testDate,
			IMEI:                   "862542070112758",
			SerialNumber:           "P16BB/W5UT00079",
			StampCode:              "5g_and_below",
		},
		CarriersTested: []string{"Entel"},
		SAEScenario:    enums.SAEScenarioLaboratory,
		Evidence: []request.MultibandaReportEvidence{
			{EvidenceType: enums.EvidenceSWVersion, URL: "http://127.0.0.1:1/sw.png"},
			{EvidenceType: enums.SAEEvidencePopUp, URL: "http://127.0.0.1:1/popup.png",
				Scenario: enums.SAEScenarioLaboratory, Operator: "Entel"},
			{EvidenceType: enums.SAEEvidenceCBHistory, URL: "http://127.0.0.1:1/cb.png",
				Scenario: enums.SAEScenarioLaboratory, Operator: "Entel"},
		},
		AdbInfoURL:                "https://example.com/adb.xlsx",
		AdbInfoOriginalFileName:   "adb.xlsx",
	}

	for _, scenario := range enums.SAEScenariosFor(enums.SAEScenarioLaboratory) {
		for _, channel := range enums.SAEChannels {
			for _, test := range enums.ReportSAETests {
				for _, operator := range enums.SAEOperators {
					result := enums.ReportResultPass
					// Technology rows are N/A: the stub device declares no radios.
					if test.RequiresTechnology != "" {
						result = enums.ReportResultNA
					}
					req.SAEResults = append(req.SAEResults, request.MultibandaReportSAEResult{
						TestID: test.ID, Scenario: scenario, Channel: channel,
						Operator: operator, Result: result,
					})
				}
			}
		}
	}

	return req
}

func newReportServiceForTest(storageURL string) (*multibandaReportService, *stubMultibandaRepo, *stubReportRepo) {
	companyID := primitive.NewObjectID()

	noRadio := false
	multibandaRepo := &stubMultibandaRepo{
		multibanda: &responses.MultibandaExpanded{
			Type:         enums.MultibandaTypeSMR,
			Company:      responses.Company{ID: companyID},
			CurrentPhase: enums.HomologationPhase_value["UNDER_EVALUATION"],
			// FM Radio is taken from the device; generation needs it declared.
			Device: responses.Device{CommunicationRadio: &noRadio},
		},
	}
	reportRepo := &stubReportRepo{}

	service := &multibandaReportService{
		reportRepository:     reportRepo,
		multibandaRepository: multibandaRepo,
		deviceRepository:     stubDeviceRepo{},
		userRepository:       stubUserRepo{user: &responses.User{IsInternal: true, Company: companyID}},
		storageService:       stubStorage{url: storageURL},
		notifier:             &stubNotifier{},
	}
	return service, multibandaRepo, reportRepo
}

func notifierOf(service *multibandaReportService) *stubNotifier {
	return service.notifier.(*stubNotifier)
}

// ---- tests ----

// Generating the report must point the process at the PDF: the automatic
// report is the multibanda test report, so everything already reading
// test_report_url picks it up without knowing this module exists.
func TestGenerateLinksReportToMultibanda(t *testing.T) {
	service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")

	generated, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	if multibandaRepo.linkCalls != 1 {
		t.Fatalf("expected the process to be linked once, got %d calls", multibandaRepo.linkCalls)
	}
	if multibandaRepo.linkedURL != generated.ReportURL {
		t.Errorf("linked url %q, want the generated url %q",
			multibandaRepo.linkedURL, generated.ReportURL)
	}
	if multibandaRepo.linkedURL == "" {
		t.Error("the process was linked to an empty url")
	}
}

// Regeneration cache-busts the URL, so the link has to be refreshed every time
// rather than only on the first generation.
func TestGenerateRelinksOnRegeneration(t *testing.T) {
	service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("first generate: %v", err)
	}

	second, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1")
	if err != nil {
		t.Fatalf("regenerate: %v", err)
	}

	// Whether the two URLs differ is down to CacheBustCertificateURL, which
	// stamps whole seconds; what matters here is that the process is re-pointed
	// at whatever the latest generation produced.
	if multibandaRepo.linkCalls != 2 {
		t.Errorf("expected a link on each generation, got %d calls", multibandaRepo.linkCalls)
	}
	if multibandaRepo.linkedURL != second.ReportURL {
		t.Errorf("after regeneration the process points at %q, want %q",
			multibandaRepo.linkedURL, second.ReportURL)
	}
}

// A failure to link must surface: silently returning the URL would leave the
// process pointing at nothing while the caller believes it succeeded.
func TestGenerateReportsLinkFailure(t *testing.T) {
	service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")
	multibandaRepo.linkErr = errNotLinked

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err == nil {
		t.Fatal("expected an error when the process could not be linked")
	}
}

// Before Under Evaluation testing is still open, so generation has to be
// refused without saving anything or touching the process.
// The report is generated during Testing (Cambios 11-Dic, point 4), so only the
// phases before Testing are rejected.
func TestGenerateRejectsPhasesBeforeTesting(t *testing.T) {
	for _, phase := range []string{"PLANNING", "SAMPLE_RECEPTION"} {
		t.Run(phase, func(t *testing.T) {
			service, multibandaRepo, reportRepo := newReportServiceForTest("https://s3/report.pdf")
			multibandaRepo.multibanda.CurrentPhase = enums.HomologationPhase_value[phase]

			_, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1")
			if !utils.IsValidationError(err) {
				t.Fatalf("expected a validation error, got %v", err)
			}
			if reportRepo.upsertCalls != 0 {
				t.Errorf("the report was saved %d times", reportRepo.upsertCalls)
			}
			if multibandaRepo.linkCalls != 0 {
				t.Errorf("the process was linked %d times", multibandaRepo.linkCalls)
			}
		})
	}
}

// Complete must keep working so a finished process can still regenerate its
// report.
func TestGenerateAllowsTestingAndLater(t *testing.T) {
	for _, phase := range []string{"TEST", "UNDER_EVALUATION", "COMPLETE"} {
		t.Run(phase, func(t *testing.T) {
			service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")
			multibandaRepo.multibanda.CurrentPhase = enums.HomologationPhase_value[phase]

			if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
				t.Fatalf("generate: %v", err)
			}
		})
	}
}

// The first generation announces the report to the internal contacts;
// regenerations are corrections and stay silent.
func TestGenerateNotifiesOnlyOnFirstGeneration(t *testing.T) {
	service, _, _ := newReportServiceForTest("https://s3/report.pdf")

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("first generate: %v", err)
	}
	if got := notifierOf(service).calls; got != 1 {
		t.Fatalf("expected one notification on the first generation, got %d", got)
	}

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if got := notifierOf(service).calls; got != 1 {
		t.Errorf("regeneration sent another notification: %d in total", got)
	}
}

// The report date is the first generation's timestamp and is stored once.
func TestGenerateStoresReportDateOnlyOnFirstGeneration(t *testing.T) {
	service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")

	first, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1")
	if err != nil {
		t.Fatalf("first generate: %v", err)
	}
	if len(multibandaRepo.reportDates) != 1 {
		t.Fatalf("expected the report date to be stored once, got %d", len(multibandaRepo.reportDates))
	}
	if got := multibandaRepo.reportDates[0].UTC().Format(time.RFC3339); got != first.GeneratedAt {
		t.Errorf("report date %s, want the generation time %s", got, first.GeneratedAt)
	}

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if len(multibandaRepo.reportDates) != 1 {
		t.Errorf("regeneration stored the report date again: %d writes", len(multibandaRepo.reportDates))
	}
}

// A draft saved after a generation keeps the generated status, so generating
// again from it is still a regeneration.
func TestGenerateDoesNotNotifyForAlreadyGeneratedReport(t *testing.T) {
	service, _, reportRepo := newReportServiceForTest("https://s3/report.pdf")
	reportRepo.report = &models.MultibandaReport{Status: enums.MultibandaReportStatusGenerated}

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got := notifierOf(service).calls; got != 0 {
		t.Errorf("expected no notification, got %d", got)
	}
}

func TestGenerateNotifiesFromDraft(t *testing.T) {
	service, _, reportRepo := newReportServiceForTest("https://s3/report.pdf")
	reportRepo.report = &models.MultibandaReport{Status: enums.MultibandaReportStatusDraft}

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got := notifierOf(service).calls; got != 1 {
		t.Errorf("expected one notification, got %d", got)
	}
}

// Nothing is announced when the report could not be linked to the process.
func TestGenerateDoesNotNotifyOnFailure(t *testing.T) {
	service, multibandaRepo, _ := newReportServiceForTest("https://s3/report.pdf")
	multibandaRepo.linkErr = errNotLinked

	if _, err := service.Generate(testMultibandaHex, buildGeneratableReport(), "user-1"); err == nil {
		t.Fatal("expected an error when the process could not be linked")
	}
	if got := notifierOf(service).calls; got != 0 {
		t.Errorf("expected no notification, got %d", got)
	}
}

var errNotLinked = &linkError{}

type linkError struct{}

func (*linkError) Error() string { return "could not link" }
