package services

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"github.com/abisaidfarias/lbtechapi/utils/mapping"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type IMultibandaReportService interface {
	GetForm(multibandaID, userID string) (*responses.MultibandaReportForm, error)
	SaveDraft(multibandaID string, req *request.MultibandaReportSave, userID string) (*responses.MultibandaReportForm, error)
	Generate(multibandaID string, req *request.MultibandaReportSave, userID string) (*responses.MultibandaReportGenerated, error)
	UploadAttachment(multibandaID, userID, kind string, fileBytes []byte, originalFileName string) (*responses.MultibandaReportForm, error)
}

type multibandaReportService struct {
	reportRepository     repositoriesMultibandaReport
	multibandaRepository repositoriesMultibanda
	deviceRepository     repositoriesDevice
	userRepository       repositoriesUser
	storageService       IStorageService
	notifier             reportGeneratedNotifier
}

// reportGeneratedNotifier sends the "test report available" email; the
// multibanda service owns the notification recipients and template.
type reportGeneratedNotifier interface {
	NotifyReportGenerated(primitive.ObjectID, string, functions.MultibandaReportEmailDetails)
}

// Narrow local interfaces keep this service decoupled from the full repository
// surfaces it does not use.
type repositoriesMultibandaReport interface {
	GetByMultibanda(primitive.ObjectID) (*models.MultibandaReport, error)
	Upsert(*models.MultibandaReport) error
	MarkGenerated(primitive.ObjectID, string, string, time.Time) error
}

type repositoriesMultibanda interface {
	GetByIdExpanded(primitive.ObjectID) (*responses.MultibandaExpanded, error)
	SetTestReportURL(primitive.ObjectID, string) error
	SetReportDate(primitive.ObjectID, time.Time) error
	SetReportAttachments(primitive.ObjectID, string, string, string, string) error
}

type repositoriesDevice interface {
	GetById(string) (*responses.Device, error)
}

type repositoriesUser interface {
	GetByID(string) (*responses.User, error)
}

func NewMultibandaReportService(
	reportRepository repositoriesMultibandaReport,
	multibandaRepository repositoriesMultibanda,
	deviceRepository repositoriesDevice,
	userRepository repositoriesUser,
	storageService IStorageService,
	notifier reportGeneratedNotifier,
) IMultibandaReportService {
	return &multibandaReportService{
		reportRepository:     reportRepository,
		multibandaRepository: multibandaRepository,
		deviceRepository:     deviceRepository,
		userRepository:       userRepository,
		storageService:       storageService,
		notifier:             notifier,
	}
}

// ---- Read ----

func (s *multibandaReportService) GetForm(multibandaID, userID string) (*responses.MultibandaReportForm, error) {
	ctx, err := s.loadContext(multibandaID, userID)
	if err != nil {
		return nil, err
	}

	form := &responses.MultibandaReportForm{
		MultibandaID:      ctx.multibandaOID,
		MultibandaType:    ctx.multibanda.Type,
		Status:            enums.MultibandaReportStatusDraft,
		IncludesSimlock:   ctx.scope.IncludesSimlock,
		IncludesMultiband: ctx.scope.IncludesMultiband,
		Prefilled:         ctx.prefilled,
		Catalogs:          mapping.MultibandaReportCatalogs(),
	}

	if ctx.report != nil {
		form.Status = ctx.report.Status
		form.Saved = mapping.MultibandaReportModelToSaved(ctx.report)
		form.ReportURL = ctx.report.ReportURL
		if !ctx.report.GeneratedAt.IsZero() {
			form.GeneratedAt = ctx.report.GeneratedAt.UTC().Format(time.RFC3339)
		}
	}

	// FM Radio is not editable in the report: show and validate the locked
	// value (the device's until the first generation).
	if form.Saved != nil {
		form.Saved.DeviceInfo.FMRadio = ctx.lockedFMRadio()
	}
	saved := mapping.MultibandaReportModelToSaveRequest(ctx.report)
	if saved == nil {
		saved = &request.MultibandaReportSave{}
	}
	saved.DeviceInfo.FMRadio = ctx.lockedFMRadio()

	// Always present, even with nothing saved: the screen needs the full list
	// of blockers to render at 0%.
	form.Validation = utils.BuildMultibandaReportValidation(saved, ctx.scope)

	return form, nil
}

// ---- Draft ----

func (s *multibandaReportService) SaveDraft(
	multibandaID string,
	req *request.MultibandaReportSave,
	userID string,
) (*responses.MultibandaReportForm, error) {
	ctx, err := s.loadContext(multibandaID, userID)
	if err != nil {
		return nil, err
	}
	if req != nil {
		req.DeviceInfo.FMRadio = ctx.lockedFMRadio()
	}
	if err := utils.ValidateMultibandaReportDraft(req, ctx.scope); err != nil {
		return nil, err
	}

	// A report that already produced a PDF stays "generated" while it is
	// edited; regeneration is what refreshes the stored document.
	status := enums.MultibandaReportStatusDraft
	if ctx.isGenerated() {
		status = enums.MultibandaReportStatusGenerated
	}

	report := mapping.MultibandaReportRequestToModel(req, ctx.multibandaOID, ctx.multibanda.Type, status)
	if err := s.reportRepository.Upsert(report); err != nil {
		return nil, err
	}
	if err := s.syncReportAttachmentsToProcess(ctx.multibandaOID, report); err != nil {
		return nil, err
	}

	return s.GetForm(multibandaID, userID)
}

// ---- Generate ----

func (s *multibandaReportService) Generate(
	multibandaID string,
	req *request.MultibandaReportSave,
	userID string,
) (*responses.MultibandaReportGenerated, error) {
	ctx, err := s.loadContext(multibandaID, userID)
	if err != nil {
		return nil, err
	}

	// The report is generated during Testing: the Testing end date (the move to
	// Under Evaluation) requires it (Cambios 11-Dic, point 4; see
	// functions.GuardTestEndNeedsReport). Later phases stay allowed for regeneration.
	if v := ctx.multibanda.SmrValidation; v != nil {
		switch v.Status {
		case models.SmrValidationPending:
			return nil, utils.NewValidationError(functions.SmrErrReportPending)
		case models.SmrValidationRejected:
			return nil, utils.NewValidationError(functions.SmrErrRejectedClosed)
		}
	}
	if ctx.multibanda.CurrentPhase < enums.HomologationPhase_value["TEST"] {
		return nil, utils.NewValidationError("report can only be generated from testing")
	}

	// FM Radio is taken from the device, so a device that does not declare it
	// blocks the first generation. Issued reports keep their stored value.
	if ctx.lockedFMRadio() == "" {
		return nil, utils.NewValidationError(ReportFMRadioNotSetMessage)
	}
	if req != nil {
		req.DeviceInfo.FMRadio = ctx.lockedFMRadio()
	}

	// Server-side completeness check, as the spec requires in addition to the
	// frontend keeping the button disabled.
	if err := utils.ValidateMultibandaReportForGeneration(req, ctx.scope); err != nil {
		return nil, err
	}

	// Only the first generation announces the report; regenerations are
	// corrections and would flood the inbox.
	firstGeneration := !ctx.isGenerated()

	report := mapping.MultibandaReportRequestToModel(
		req, ctx.multibandaOID, ctx.multibanda.Type, enums.MultibandaReportStatusGenerated)
	if err := s.reportRepository.Upsert(report); err != nil {
		return nil, err
	}

	pdfData := s.buildPDFData(context.Background(), ctx, report)
	pdfBytes, err := functions.BuildMultibandaReportPDF(pdfData)
	if err != nil {
		return nil, fmt.Errorf("generate multibanda report pdf: %w", err)
	}

	fileName := functions.BuildMultibandaReportFileName(
		ctx.prefilled.CommercialName, ctx.prefilled.SoftwareVersion, report.DeviceInfo.TestDate)
	objectKey := multibandaReportObjectKey(ctx.multibandaOID.Hex(), ctx.prefilled.TechnicalModel)

	if s.storageService == nil {
		return nil, fmt.Errorf("storage not configured")
	}
	baseURL, err := s.storageService.UploadFileWithKeyAndName(pdfBytes, objectKey, fileName)
	if err != nil {
		return nil, fmt.Errorf("upload multibanda report: %w", err)
	}

	// Regeneration overwrites the same key, so bust caches the same way the
	// OABI certificate does.
	reportURL := functions.CacheBustCertificateURL(baseURL)
	generatedAt := time.Now()
	if err := s.reportRepository.MarkGenerated(ctx.multibandaOID, reportURL, userID, generatedAt); err != nil {
		return nil, err
	}

	// The generated PDF is the process's test report: the automatic report
	// replaces the manual upload of the old flow, so everything already reading
	// test_report_url (the detail screen, the phase change email) points at it
	// without those places having to know the report module exists.
	//
	// Regeneration produces a new cache-busted URL, so this runs every time and
	// not only on the first generation.
	if err := s.multibandaRepository.SetTestReportURL(ctx.multibandaOID, reportURL); err != nil {
		return nil, fmt.Errorf("link multibanda test report: %w", err)
	}
	if err := s.syncReportAttachmentsToProcess(ctx.multibandaOID, report); err != nil {
		return nil, err
	}

	if firstGeneration {
		// The report is already generated and linked at this point, so a failure
		// here is logged rather than failing a request the user would retry as a
		// regeneration, which would never set the date or send the email.
		if err := s.multibandaRepository.SetReportDate(ctx.multibandaOID, generatedAt); err != nil {
			log.Printf("multibanda report date (%s): %v", ctx.multibandaOID.Hex(), err)
		}
		if s.notifier != nil {
			s.notifier.NotifyReportGenerated(ctx.multibandaOID, userID, functions.MultibandaReportEmailDetails{
				FMRadio:   report.DeviceInfo.FMRadio,
				StampCode: report.DeviceInfo.StampCode,
			})
		}
	}

	return &responses.MultibandaReportGenerated{
		ReportURL:   reportURL,
		FileName:    fileName,
		GeneratedAt: generatedAt.UTC().Format(time.RFC3339),
	}, nil
}

// ReportFMRadioNotSetMessage is the generation error when the device does not
// declare FM Radio (communication_radio is null).
const ReportFMRadioNotSetMessage = "FM Radio is not set for this device. Set it in Devices."

// ---- Shared loading ----

type multibandaReportContext struct {
	multibandaOID primitive.ObjectID
	multibanda    *responses.MultibandaExpanded
	report        *models.MultibandaReport
	scope         utils.MultibandaReportScope
	prefilled     responses.MultibandaReportPrefilled
}

func (s *multibandaReportService) loadContext(multibandaID, userID string) (*multibandaReportContext, error) {
	oid, err := primitive.ObjectIDFromHex(multibandaID)
	if err != nil {
		return nil, utils.NewValidationError("invalid multibanda id")
	}

	user, err := s.userRepository.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("%w", utils.ErrorForbidden)
	}

	multibanda, err := s.multibandaRepository.GetByIdExpanded(oid)
	if err != nil {
		return nil, err
	}
	if multibanda == nil {
		return nil, utils.NewValidationError("multibanda not found")
	}

	if !functions.UserHasClientAccess(user, multibanda.Company.ID) {
		return nil, fmt.Errorf("%w", utils.ErrorForbidden)
	}
	if !user.IsInternal && multibanda.Company.ID != user.Company {
		return nil, fmt.Errorf("%w", utils.ErrorForbidden)
	}

	report, err := s.reportRepository.GetByMultibanda(oid)
	if err != nil {
		return nil, err
	}

	prefilled := buildReportPrefilled(multibanda)
	includesInitialBlocks := enums.ReportIncludesSimlockAndMultiband(multibanda.Type)

	return &multibandaReportContext{
		multibandaOID: oid,
		multibanda:    multibanda,
		report:        report,
		prefilled:     prefilled,
		scope: utils.MultibandaReportScope{
			MultibandaType:    multibanda.Type,
			IncludesSimlock:   includesInitialBlocks,
			IncludesMultiband: includesInitialBlocks,
			SupportsGSM:       prefilled.SupportsGSM,
			SupportsUMTS:      prefilled.SupportsUMTS,
			SupportsLTE:       prefilled.SupportsLTE,
			Supports5GSA:      prefilled.Supports5GSA,
		},
	}, nil
}

// isGenerated reports whether the report already produced a PDF.
func (c *multibandaReportContext) isGenerated() bool {
	return c.report != nil && c.report.Status == enums.MultibandaReportStatusGenerated
}

// lockedFMRadio is the FM Radio value the report must hold, ignoring the
// client: the device's value until the first generation, and the stored value
// afterwards, so issued reports never change. A generated report that somehow
// stored no value falls back to the device.
func (c *multibandaReportContext) lockedFMRadio() string {
	if c.isGenerated() && strings.TrimSpace(c.report.DeviceInfo.FMRadio) != "" {
		return c.report.DeviceInfo.FMRadio
	}
	return c.prefilled.FMRadio
}

func buildReportPrefilled(multibanda *responses.MultibandaExpanded) responses.MultibandaReportPrefilled {
	sar := ""
	if multibanda.Device.SarValue > 0 {
		sar = strconv.FormatFloat(multibanda.Device.SarValue, 'f', 2, 64) + " W/KG" +
			utils.SarReferenceSuffix(multibanda.Device.SarReference)
	}

	return responses.MultibandaReportPrefilled{
		Manufacturer:   strings.TrimSpace(multibanda.Brand.Name),
		CommercialName: strings.TrimSpace(multibanda.Device.CommercialModel),
		TechnicalModel: strings.TrimSpace(multibanda.Device.TechnicalModel),
		// HW/SW versions come from the multibanda process, not the device
		// catalog: they identify the exact build under evaluation.
		HardwareVersion: strings.TrimSpace(multibanda.HardwareVersion),
		SoftwareVersion: strings.TrimSpace(multibanda.SoftwareVersion),
		SARValue:        sar,
		SarReference:    multibanda.Device.SarReference,
		OperativeSystemType: functions.FormatMultibandaOsVersion(
			multibanda.OsVersionView, multibanda.Device.PlatformOs, multibanda.OsVersion),
		FMRadio: enums.ReportFMRadioFromDevice(multibanda.Device.CommunicationRadio),
		// Network flags are nullable; undeclared (nil) means "not supported"
		// for SAE applicability, so those tests stay N/A.
		SupportsGSM:  functions.IsTrue(multibanda.Device.NetworkGsm),
		SupportsUMTS: functions.IsTrue(multibanda.Device.NetworkWcdma),
		SupportsLTE:  functions.IsTrue(multibanda.Device.NetworkLte),
		// Only 5G SA enables the NR SAE test; 5G NSA or an undeclared (nil)
		// value leaves it N/A.
		Supports5GSA: functions.IsTrue(multibanda.Device.Network5gSa),
	}
}

// ---- PDF data assembly ----

func (s *multibandaReportService) buildPDFData(
	ctx context.Context,
	rc *multibandaReportContext,
	report *models.MultibandaReport,
) functions.MultibandaReportPDFData {
	now := time.Now()
	stampImage, stampLabel := stampImageBytes(report.DeviceInfo.StampCode)

	data := functions.MultibandaReportPDFData{
		ProcessTypeLabel:       enums.MultibandaTypeLabels[rc.multibanda.Type],
		ReportDate:             functions.FormatMultibandaEmailInstant(now),
		Manufacturer:           rc.prefilled.Manufacturer,
		CommercialName:         rc.prefilled.CommercialName,
		TechnicalModel:         rc.prefilled.TechnicalModel,
		HardwareVersion:        rc.prefilled.HardwareVersion,
		SoftwareVersion:        rc.prefilled.SoftwareVersion,
		SARValue:               rc.prefilled.SARValue,
		CBSPackage:             report.DeviceInfo.CBSPackage,
		GooglePlaySystemUpdate: report.DeviceInfo.GooglePlaySystemUpdate,
		OperativeSystemType:    rc.prefilled.OperativeSystemType,
		PreferredNetwork:       report.DeviceInfo.PreferredNetwork,
		FMRadio:                report.DeviceInfo.FMRadio,
		TestDate:               functions.FormatMultibandaEmailDate(report.DeviceInfo.TestDate),
		IMEI:                   report.DeviceInfo.IMEI,
		SerialNumber:           report.DeviceInfo.SerialNumber,
		StampImage:             stampImage,
		StampLabel:             stampLabel,
		CarriersTested:         report.CarriersTested,
		IncludesSimlock:        rc.scope.IncludesSimlock,
		IncludesMultiband:      rc.scope.IncludesMultiband,
		FMRadioTestApplies:     report.DeviceInfo.FMRadio == enums.ReportFMRadioSupported,
		FMRadioTestResult:      report.FMRadioResult,
		FMRadioTestComment:     report.FMRadioComment,
		GeneratedAt:            now,
		Year:                   now.Year(),
	}

	if data.IncludesSimlock {
		data.SimlockRows = buildSimlockRows(report.SimlockResults, report.CarriersTested)
	}
	if data.IncludesMultiband {
		data.BandGroups = buildBandGroups(report.BandResults)
	}

	scenarios := enums.SAEScenariosFor(report.SAEScenario)
	data.SAEScenario = saeScenarioLabel(report.SAEScenario)
	data.SAEBlocks = buildSAEBlocks(report.SAEResults, scenarios)

	// SW Version is printed in Device Information; the other two under SAE.
	data.SWVersionPhoto = s.fetchEvidenceImage(ctx, report.Evidence, enums.EvidenceSWVersion)
	data.SAEEvidence = s.buildEvidenceItems(ctx, report.Evidence)

	return data
}

// buildSimlockRows walks the fixed test catalog against the carriers actually
// tested, so the PDF keeps a stable order regardless of payload ordering and
// never prints a carrier the device was not evaluated against.
func buildSimlockRows(
	results []models.MultibandaReportSimlockResult,
	carriersTested []string,
) []functions.MultibandaReportSimlockRow {
	index := make(map[string]models.MultibandaReportSimlockResult, len(results))
	for _, r := range results {
		index[r.TestID+"|"+r.Carrier] = r
	}

	mnc := make(map[string]string, len(enums.ReportSimlockCarriers))
	for _, c := range enums.ReportSimlockCarriers {
		mnc[c.Name] = c.MNC
	}

	rows := make([]functions.MultibandaReportSimlockRow, 0, len(results))
	for _, test := range enums.ReportSimlockTests {
		for _, carrier := range carriersTested {
			r := index[test.ID+"|"+carrier]
			rows = append(rows, functions.MultibandaReportSimlockRow{
				TestID:  test.ID,
				Name:    test.Name,
				Carrier: carrier,
				MNC:     mnc[carrier],
				Result:  r.Result,
				Comment: r.Comment,
			})
		}
	}
	return rows
}

func buildBandGroups(results []models.MultibandaReportBandResult) []functions.MultibandaReportBandGroup {
	index := make(map[string]models.MultibandaReportBandResult, len(results))
	for _, r := range results {
		index[r.Technology+"|"+r.Band] = r
	}

	groups := make([]functions.MultibandaReportBandGroup, 0, len(enums.ReportBandCatalog))
	for _, tech := range enums.ReportBandCatalog {
		group := functions.MultibandaReportBandGroup{Technology: tech.Label}
		for _, band := range tech.Bands {
			r := index[tech.Code+"|"+band]
			group.Bands = append(group.Bands, functions.MultibandaReportBandRow{
				Band: band, Result: r.Result, Comment: r.Comment,
			})
		}
		groups = append(groups, group)
	}
	return groups
}

func buildSAEBlocks(results []models.MultibandaReportSAEResult, scenarios []string) []functions.MultibandaReportSAEBlock {
	index := make(map[string]models.MultibandaReportSAEResult, len(results))
	for _, r := range results {
		index[r.TestID+"|"+r.Scenario+"|"+r.Channel+"|"+r.Operator] = r
	}

	blocks := make([]functions.MultibandaReportSAEBlock, 0, len(scenarios)*len(enums.SAEChannels))
	for _, scenario := range scenarios {
		for _, channel := range enums.SAEChannels {
			block := functions.MultibandaReportSAEBlock{
				ScenarioLabel: enums.SAEScenarioLabels[scenario],
				Channel:       channel,
				Operators:     enums.SAEOperators,
			}
			for _, test := range enums.ReportSAETests {
				row := functions.MultibandaReportSAERow{TestID: test.ID, Name: test.Name}
				for _, operator := range enums.SAEOperators {
					r := index[test.ID+"|"+scenario+"|"+channel+"|"+operator]
					row.Results = append(row.Results, r.Result)
					row.Comments = append(row.Comments, r.Comment)
				}
				block.Rows = append(block.Rows, row)
			}
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func (s *multibandaReportService) buildEvidenceItems(
	ctx context.Context,
	evidence []models.MultibandaReportEvidence,
) []functions.MultibandaReportEvidenceItem {
	index := make(map[string]models.MultibandaReportEvidence, len(evidence))
	for _, e := range evidence {
		index[e.EvidenceType] = e
	}

	items := make([]functions.MultibandaReportEvidenceItem, 0, len(enums.RequiredSAEEvidenceTypes))
	for _, evidenceType := range enums.RequiredSAEEvidenceTypes {
		e, ok := index[evidenceType]
		if !ok {
			continue
		}
		items = append(items, functions.MultibandaReportEvidenceItem{
			Label:         enums.EvidenceLabels[evidenceType],
			ScenarioLabel: enums.SAEScenarioLabels[e.Scenario],
			Operator:      e.Operator,
			Image:         fetchReportImage(ctx, e.URL),
		})
	}
	return items
}

// fetchEvidenceImage pulls a single screenshot by type, used for the SW Version
// capture that belongs to Device Information rather than the SAE block.
func (s *multibandaReportService) fetchEvidenceImage(
	ctx context.Context,
	evidence []models.MultibandaReportEvidence,
	evidenceType string,
) []byte {
	for _, e := range evidence {
		if e.EvidenceType == evidenceType {
			return fetchReportImage(ctx, e.URL)
		}
	}
	return nil
}

func saeScenarioLabel(selection string) string {
	switch selection {
	case enums.SAEScenarioBoth:
		return "Both"
	default:
		return enums.SAEScenarioLabels[selection]
	}
}
