package services

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/abisaidfarias/lbtechapi/models"
	"github.com/abisaidfarias/lbtechapi/repositories"
	"github.com/abisaidfarias/lbtechapi/utils"
	"github.com/abisaidfarias/lbtechapi/utils/enums"
	"github.com/abisaidfarias/lbtechapi/utils/functions"
	"github.com/abisaidfarias/lbtechapi/viewmodels/request"
	"github.com/abisaidfarias/lbtechapi/viewmodels/responses"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func refReport(at time.Time, fm, stamp string) *repositories.SmrSourceReport {
	return &repositories.SmrSourceReport{ReportID: primitive.NewObjectID(), MultibandaID: primitive.NewObjectID(),
		Type: enums.MultibandaTypeSMR, SoftwareVersion: "SW1", ReportURL: "https://x/r.pdf",
		ReportDate: &at, FMRadio: fm, StampCode: stamp}
}

func refApproval(at time.Time, fm bool, stamp string) *repositories.SmrSourceApproval {
	return &repositories.SmrSourceApproval{MultibandaID: primitive.NewObjectID(), DecidedAt: at, FMRadio: &fm, StampCode: stamp}
}

func TestNewestMultibandaReference(t *testing.T) {
	t1 := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)
	yes, no := true, false
	for name, c := range map[string]struct {
		report   *repositories.SmrSourceReport
		approval *repositories.SmrSourceApproval
		source   string
		fm       *bool
		stamp    string
	}{
		"none":           {nil, nil, "none", nil, ""},
		"report only":    {refReport(t1, "Supported", "2g"), nil, "report", &yes, "2g"},
		"not supported":  {refReport(t1, "Not Supported", "2g"), nil, "report", &no, "2g"},
		"N/A":            {refReport(t1, "N/A", "2g"), nil, "report", nil, "2g"},
		"empty fm":       {refReport(t1, "", ""), nil, "report", nil, ""},
		"approval only":  {nil, refApproval(t1, false, "2g_3g"), "smr_approval", &no, "2g_3g"},
		"approval newer": {refReport(t1, "Supported", "2g"), refApproval(t2, false, "2g_3g"), "smr_approval", &no, "2g_3g"},
		"report newer":   {refReport(t2, "N/A", ""), refApproval(t1, true, "2g_3g"), "report", nil, ""}, // whole, never mixed
		"equal":          {refReport(t1, "Supported", "2g"), refApproval(t1, false, "2g_3g"), "report", &yes, "2g"},
	} {
		got := newestMultibandaReference(c.report, c.approval)
		if got.Source != c.source || !sameBoolPtr(got.FMRadio, c.fm) || got.StampCode != c.stamp || got.LastReport != c.report {
			t.Errorf("%s: %+v", name, got)
		}
		if (got.Date == nil) != (c.source == "none") {
			t.Errorf("%s: date %v", name, got.Date)
		}
		if c.source == "smr_approval" && (!got.ReportID.IsZero() || got.MultibandaID != c.approval.MultibandaID) {
			t.Errorf("%s: source ids %+v", name, got)
		}
	}
}

// The reference is asked for the device being tested, excluding the request.
func TestSmrReferenceIsAskedByDevice(t *testing.T) {
	f := newSmrFixture(t, nil, "2g")
	if _, err := f.s.Get(f.id, "u"); err != nil {
		t.Fatal(err)
	}
	if f.repo.askedDevice != f.repo.m.Device.ID || f.repo.askedExclude != f.repo.m.ID {
		t.Fatal("wrong device or exclusion")
	}
}

func TestSmrGetNewFields(t *testing.T) {
	on := true
	f := newSmrFixture(t, &on, "2g")
	created := time.Date(2026, 12, 1, 1, 49, 0, 0, time.UTC)
	m := f.repo.m
	m.SoftwareVersion, m.HardwareVersion, m.OsVersion, m.RequesterName = "S2", "H1", "16", "Camilo"
	m.CreatedDate = &created
	m.Device.PlatformOs, m.Device.SarReference = "Android", "10g"
	f.repo.approval = refApproval(created, false, "2g_3g")
	got, err := f.s.Get(f.id, "u")
	if err != nil {
		t.Fatal(err)
	}
	if got.ValuesSource != "smr_approval" || !got.ValuesDate.Equal(created) || *got.FMRadio || got.StampCode != "2g_3g" {
		t.Errorf("values: %+v", got)
	}
	// Open PDF keeps opening the last report.
	if l := got.LastReport; l == nil || l.SoftwareVersion != "SW1" || l.ReportURL == "" || l.FMRadio == nil || !*l.FMRadio || l.StampCode != "2g" {
		t.Errorf("last_report: %+v", got.LastReport)
	}
	want := responses.SmrRequestInfo{SoftwareVersion: "S2", HardwareVersion: "H1", PlatformOs: "Android", OsVersion: "16",
		SarReference: "10g", RequestedAt: &created, RequesterName: "Camilo"}
	if got.Request != want {
		t.Errorf("request: %+v", got.Request)
	}
	m.Device.SarValue = 0.98
	if got, _ = f.s.Get(f.id, "u"); got.Request.SarValue == nil || *got.Request.SarValue != 0.98 {
		t.Errorf("sar_value: %+v", got.Request)
	}
}

// Without a reference the device value is NOT a fallback.
func TestSmrNoReferenceIgnoresDevice(t *testing.T) {
	on := true
	f := newSmrFixture(t, &on, "")
	got, err := f.s.Get(f.id, "u")
	if err != nil || got.FMRadio != nil || got.StampCode != "" || got.ValuesSource != "none" || got.ValuesDate != nil || got.LastReport != nil {
		t.Fatalf("%+v %v", got, err)
	}
	_, err = f.s.Approve(f.id, "u", &request.SmrValidationApprove{StampCode: "2g"})
	wantErr(t, err, functions.SmrErrFMRadioRequired)
	_, err = f.s.Approve(f.id, "u", &request.SmrValidationApprove{FMRadio: &on})
	wantErr(t, err, functions.SmrErrStampRequired)
}

// The device changes when it differs from the approved value, even when the
// reference already had that value (no correction, no comment).
func TestSmrApproveUpdatesDeviceIndependentlyOfReference(t *testing.T) {
	on, off := true, false
	f := newSmrFixture(t, &on, "2g") // report: Supported
	f.repo.m.Device.CommunicationRadio = &off
	if _, err := f.s.Approve(f.id, "u", &request.SmrValidationApprove{FMRadio: &on, StampCode: "2g"}); err != nil {
		t.Fatal(err)
	}
	if len(f.devices.set) != 1 || !f.devices.set[0] {
		t.Errorf("device = %v", f.devices.set)
	}

	// Correcting the reference to what the device already has: comment needed,
	// device untouched.
	f = newSmrFixture(t, &on, "2g")
	f.repo.m.Device.CommunicationRadio = &off
	_, err := f.s.Approve(f.id, "u", &request.SmrValidationApprove{FMRadio: &off, StampCode: "2g"})
	wantErr(t, err, functions.SmrErrCommentOnCorrection)
	if _, err := f.s.Approve(f.id, "u", &request.SmrValidationApprove{FMRadio: &off, StampCode: "2g", Comment: "c"}); err != nil {
		t.Fatal(err)
	}
	if len(f.devices.set) != 0 {
		t.Errorf("device = %v", f.devices.set)
	}
}

func TestSmrRejectLogsReference(t *testing.T) {
	on := true
	f := newSmrFixture(t, &on, "")
	f.repo.approval = refApproval(time.Now(), false, "2g_3g")
	got, err := f.s.Reject(f.id, "u", &request.SmrValidationReject{Comment: "no"})
	if err != nil {
		t.Fatal(err)
	}
	l := got.Log[0]
	if l.FMRadioOriginal == nil || *l.FMRadioOriginal || l.StampOriginal != "2g_3g" || l.StampFinal != "2g_3g" ||
		l.SourceReportID != "" || l.SourceMultibandaID != f.repo.approval.MultibandaID.Hex() {
		t.Fatalf("log = %+v", l)
	}
}

// ---- emails ----

type emailRepoStub struct {
	repositories.IMultibandaRepository
	*smrRepoStub
	created *models.Multibanda
}

func (e emailRepoStub) GetByIdExpanded(id primitive.ObjectID) (*responses.MultibandaExpanded, error) {
	return e.smrRepoStub.GetByIdExpanded(id)
}
func (e emailRepoStub) ApplySmrDecision(a primitive.ObjectID, b primitive.M, c models.SmrValidationEntry) (bool, error) {
	return e.smrRepoStub.ApplySmrDecision(a, b, c)
}
func (e emailRepoStub) LastGeneratedReportOfDevice(a, b primitive.ObjectID) (*repositories.SmrSourceReport, error) {
	return e.smrRepoStub.LastGeneratedReportOfDevice(a, b)
}
func (e emailRepoStub) LastSmrApprovalOfDevice(a, b primitive.ObjectID) (*repositories.SmrSourceApproval, error) {
	return e.smrRepoStub.LastSmrApprovalOfDevice(a, b)
}
func (e emailRepoStub) GeneratedReportOf(a primitive.ObjectID) (*repositories.SmrSourceReport, error) {
	return e.smrRepoStub.GeneratedReportOf(a)
}
func (e emailRepoStub) SmrApprovalOf(a primitive.ObjectID) (*repositories.SmrSourceApproval, error) {
	return e.smrRepoStub.SmrApprovalOf(a)
}

type emailDeviceStub struct {
	repositories.IDeviceRepository
	device responses.Device
}

func (d emailDeviceStub) GetById(string) (*responses.Device, error) { return &d.device, nil }

type emailBrandStub struct{ repositories.IBrandRepository }

func (emailBrandStub) GetById(string) (*responses.Brand, error) {
	return &responses.Brand{Name: "VIVO"}, nil
}

type emailUserStub struct{ repositories.IUserRepository }

func (emailUserStub) GetByID(string) (*responses.User, error) {
	return &responses.User{ID: primitive.NewObjectID(), Name: "Ana", LastName: "Soto", IsInternal: true}, nil
}
func (emailUserStub) GetProfileByID(primitive.ObjectID) (*responses.Profile, error) {
	return &responses.Profile{Claims: []responses.Claim{{Name: enums.CanWriteMultibanda, Allow: true}}}, nil
}

type sentEmail struct {
	to      []string
	subject string
	data    functions.MultibandaPhaseEmailData
	html    string
}

func captureEmails(t *testing.T) *[]sentEmail {
	t.Helper()
	var sent []sentEmail
	r, s := multibandaRecipients, sendMultibandaEmail
	t.Cleanup(func() { multibandaRecipients, sendMultibandaEmail = r, s })
	multibandaRecipients = func(primitive.ObjectID, bool) ([]string, bool) { return []string{"a@lb.test"}, false }
	sendMultibandaEmail = func(to []string, subject string, data functions.MultibandaPhaseEmailData) error {
		html, err := functions.RenderMultibandaPhaseEmailHTML(data, templatePathForServices(t))
		if err != nil {
			t.Fatal(err)
		}
		sent = append(sent, sentEmail{to, subject, data, string(html)})
		return nil
	}
	return &sent
}

func emailService(repo *smrRepoStub) *multibandaService {
	return &multibandaService{
		multibandaRepository: emailRepoStub{smrRepoStub: repo},
		userRepository:       emailUserStub{},
		brandRepository:      emailBrandStub{},
		deviceRepository: emailDeviceStub{device: responses.Device{CommercialModel: "Y29", TechnicalModel: "V1",
			SarValue: 0.98, SarReference: "10g"}},
	}
}

func notifyFor(typ string, phase int) *request.MultibandaNotify {
	return &request.MultibandaNotify{ID: primitive.NewObjectID().Hex(), Device: primitive.NewObjectID().Hex(),
		Type: typ, CurrentPhase: phase, SarReference: "10g", TestReportUrl: "https://x/r.pdf",
		MultibandCertificateUrl: "https://x/c.pdf",
		TestStartDate:           time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)}
}

// Every Multi-band process shows FM Radio and the stamp when it moves to Under
// evaluation: own report, own approval, reference, or a dash.
func TestUnderEvaluationEmail(t *testing.T) {
	now := time.Now()
	ref := refReport(now, "Not Supported", "2g")
	for name, c := range map[string]struct {
		repo      smrRepoStub
		fm, stamp string
	}{
		"own report":   {smrRepoStub{ownReport: refReport(now, "Supported", "5g_and_below"), source: ref}, "Supported", "5g_and_below"},
		"own approval": {smrRepoStub{ownApproval: refApproval(now, true, "4g_and_below"), source: ref}, "Supported", "4g_and_below"},
		"reference":    {smrRepoStub{source: ref}, "Not Supported", "2g"},
		"approval ref": {smrRepoStub{source: ref, approval: refApproval(now.Add(time.Hour), true, "2g_3g")}, "Supported", "2g_3g"},
		"none":         {smrRepoStub{}, "—", ""},
	} {
		for _, typ := range []string{"initial", enums.MultibandaTypeSMR} {
			sent := captureEmails(t)
			repo := c.repo
			emailService(&repo).notify(notifyFor(typ, 3), primitive.NewObjectID(), utils.PHASE, "u", nil)
			if len(*sent) != 1 {
				t.Fatalf("%s: %d emails", name, len(*sent))
			}
			e := (*sent)[0]
			label := "—"
			if st, ok := enums.StampByCode(c.stamp); ok {
				label = st.Label
			}
			if e.subject != "Subject: Test End Date Multibanda VIVO Y29" || !e.data.ShowReportDetails ||
				e.data.FMRadio != c.fm || e.data.StampLabel != label || e.data.MainMessage != utils.MULTIBANDA_UNDER_MAIN_MESSAGE ||
				e.data.TestStartDate != "20/11/2026" || e.data.SARValue != "0.98 W/Kg (over 10g)" || e.data.TestReportURL == "" {
				t.Errorf("%s/%s: %q %+v", name, typ, e.subject, e.data)
			}
			if !strings.Contains(e.html, "Stamp Type") {
				t.Errorf("%s: row missing", name)
			}
		}
	}
}

// Every other Multi-band email shows the device's FM Radio but no Stamp Type.
func TestOtherEmailsShowFMRadioWithoutStamp(t *testing.T) {
	radio := true
	for phase := 0; phase <= 4; phase++ {
		for _, key := range []string{utils.CREATE, utils.PHASE} {
			if key == utils.PHASE && phase == 3 {
				continue
			}
			sent := captureEmails(t)
			n := notifyFor("initial", phase)
			n.Status = 1
			n.DeviceFMRadio = &radio
			emailService(&smrRepoStub{source: refReport(time.Now(), "Not Supported", "2g")}).
				notify(n, primitive.NewObjectID(), key, "u", nil)
			if len(*sent) != 1 || (*sent)[0].data.ShowReportDetails || strings.Contains((*sent)[0].html, "Stamp Type") {
				t.Errorf("key %s phase %d: Stamp Type must not show", key, phase)
				continue
			}
			if (*sent)[0].data.FMRadio != "Supported" || !strings.Contains((*sent)[0].html, "<strong>FM Radio</strong>") {
				t.Errorf("key %s phase %d: FM Radio must show the device value, got %q", key, phase, (*sent)[0].data.FMRadio)
			}
		}
	}
}

func TestReportEmailSubjects(t *testing.T) {
	sent := captureEmails(t)
	s := emailService(&smrRepoStub{})
	details := functions.MultibandaReportEmailDetails{FMRadio: "Supported", StampCode: "2g"}
	s.notify(notifyFor(enums.MultibandaTypeSMR, 3), primitive.NewObjectID(), utils.REPORT, "u", &details)
	details.WithoutTesting = true
	s.notify(notifyFor(enums.MultibandaTypeSMR, 3), primitive.NewObjectID(), utils.REPORT, "u", &details)
	normal, smr := (*sent)[0], (*sent)[1]
	if normal.subject != "Subject: Test Report Available Multibanda VIVO Y29" ||
		normal.data.HeaderTitle != "Multibanda Test Report Notification" || normal.data.TestReportURL == "" ||
		!strings.Contains(normal.html, "Updated By") {
		t.Errorf("normal: %q %+v", normal.subject, normal.data)
	}
	if smr.subject != "Subject: SMR without Testing confirmed VIVO Y29" ||
		smr.data.HeaderTitle != "Multibanda SMR without Testing Notification" || strings.Contains(smr.html, "Download") ||
		smr.data.TestStartDate != "N/A" {
		t.Errorf("smr: %q %+v", smr.subject, smr.data)
	}
	for _, want := range []string{"Validated By", "Ana Soto", "Supported", "0.98 W/Kg (over 10g)", "(no testing required)", "View in Platform"} {
		if !strings.Contains(smr.html, want) {
			t.Errorf("smr email without %q", want)
		}
	}
}

func TestSmrPendingEmailContent(t *testing.T) {
	created := time.Date(2026, 12, 1, 1, 49, 0, 0, time.UTC) // 30/11 22:49 in Chile
	m := &responses.MultibandaExpanded{ID: primitive.NewObjectID(), RequesterName: "Camilo E", CreatedDate: &created,
		PlanningDate: &created, Brand: responses.Brand{Name: "VIVO"}, Device: responses.Device{CommercialModel: "Y29"}}
	report := refReport(time.Date(2026, 11, 2, 1, 0, 0, 0, time.UTC), "Supported", "2g")
	subject, data := BuildSmrPendingEmail(m, report, newestMultibandaReference(report, nil))
	if subject != "Subject: SMR without testing - validation required · VIVO Y29" {
		t.Errorf("subject %q", subject)
	}
	if want := functions.FormatMultibandaTypeLabel(report.Type) + " · SW SW1 · issued 01/11/2026"; data.BaseReport != want {
		t.Errorf("base report %q want %q", data.BaseReport, want)
	}
	if data.NotificationDate != "30/11/2026" || data.PlanningDate != "30/11/2026" {
		t.Errorf("dates %q %q", data.NotificationDate, data.PlanningDate)
	}
	raw, err := functions.RenderMultibandaPhaseEmailHTML(data, templatePathForServices(t))
	if err != nil {
		t.Fatal(err)
	}
	if data.FMRadio != "Supported" || data.StampLabel == "—" {
		t.Errorf("reference values: %q %q", data.FMRadio, data.StampLabel)
	}
	for _, want := range []string{"Dear LB Testers team,", SmrPendingBanner, "SMR No Testing", "Requested By", "Camilo E",
		"<strong>FM Radio</strong>", "<strong>Stamp Type</strong>",
		"Base report", "Validate in Platform", "?validate=" + m.ID.Hex()} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("missing %q", want)
		}
	}
	if _, data = BuildSmrPendingEmail(m, nil, newestMultibandaReference(nil, nil)); data.BaseReport != "No previous report" ||
		data.FMRadio != "—" || data.StampLabel != "—" || !data.ShowReportDetails {
		t.Errorf("no report: %q %q %q", data.BaseReport, data.FMRadio, data.StampLabel)
	}
}

func TestSmrPendingEmailWithoutRecipientsIsLogged(t *testing.T) {
	sent := captureEmails(t)
	orig := smrInternalRecipients
	defer func() { smrInternalRecipients = orig }()
	smrInternalRecipients = func(primitive.ObjectID) ([]string, bool) { return nil, true }
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	emailService(&smrRepoStub{}).NotifySmrValidationPending(&responses.MultibandaExpanded{ID: primitive.NewObjectID()})
	if len(*sent) != 0 || !strings.Contains(out.String(), "no internal recipients") {
		t.Fatalf("sent %d, log %q", len(*sent), out.String())
	}
}

// ---- SAR reference ----

func TestCreateRequiresSarReference(t *testing.T) {
	s := emailService(&smrRepoStub{})
	s.companyRepository = emailCompanyStub{}
	req := &request.Multibanda{Company: primitive.NewObjectID().Hex(), Device: primitive.NewObjectID().Hex(),
		Brand: primitive.NewObjectID().Hex(), SoftwareVersion: "S", OsVersion: "16", Type: enums.MultibandaTypeSMR,
		EvaluationType: []string{enums.MultibandaEvalSAEMultibandaCertificate}, PlanningDate: time.Now()}
	if err := utils.ValidateMultibandaCreateRequest(req); err != nil {
		t.Fatal(err)
	}
	s.deviceRepository = emailDeviceStub{}
	_, err := s.Create(req, "u")
	wantErr(t, err, utils.SarReferenceErrNotSet)

	// With the reference it goes past the check (stopped here by "duplicate").
	s.deviceRepository = emailDeviceStub{device: responses.Device{SarReference: "1g"}}
	s.multibandaRepository = existingRepoStub{}
	_, err = s.Create(req, "u")
	wantErr(t, err, "a multibanda record already exists for this company, device, software_version and os_version")
}

type emailCompanyStub struct {
	repositories.ICompanyRepository
}

func (emailCompanyStub) GetById(string) (*responses.Company, error) { return &responses.Company{}, nil }

type existingRepoStub struct {
	repositories.IMultibandaRepository
}

func (existingRepoStub) ExistsByCompanyDeviceSoftwareOsVersion(_, _ primitive.ObjectID, _, _ string) (bool, error) {
	return true, nil
}

func TestDeviceRejectsInvalidSarReference(t *testing.T) {
	bad := "5g"
	s := &deviceService{}
	if _, err := s.Create(&request.Device{SarReference: &bad}, "u"); err == nil || err.Error() != utils.SarReferenceErrInvalid {
		t.Errorf("create: %v", err)
	}
	wantErr(t, s.Update("x", &request.Device{SarReference: &bad}, "u"), utils.SarReferenceErrInvalid)
}

func TestReportPrefilledSar(t *testing.T) {
	m := &responses.MultibandaExpanded{Device: responses.Device{SarValue: 0.98, SarReference: "10g"}}
	if got := buildReportPrefilled(m); got.SARValue != "0.98 W/KG (over 10g)" || got.SarReference != "10g" {
		t.Errorf("%+v", got)
	}
	m.Device.SarReference = ""
	if got := buildReportPrefilled(m); got.SARValue != "0.98 W/KG" {
		t.Errorf("%+v", got)
	}
	m.Device = responses.Device{SarReference: "1g"}
	if got := buildReportPrefilled(m); got.SARValue != "" {
		t.Errorf("%+v", got)
	}
}

// The creation subject ends with the process type; an SMR without testing
// says so there and in the body.
func TestCreateEmailSubjectHasProcessType(t *testing.T) {
	off := false
	for _, c := range []struct {
		typ      string
		requires *bool
		want     string
	}{
		{"initial", nil, functions.FormatMultibandaTypeLabel("initial")},
		{enums.MultibandaTypeMR, nil, "MR"},
		{enums.MultibandaTypeSMR, nil, "SMR"},
		{enums.MultibandaTypeSMR, &off, "SMR No Testing"},
	} {
		sent := captureEmails(t)
		n := notifyFor(c.typ, 0)
		n.RequiresTesting = c.requires
		emailService(&smrRepoStub{}).notify(n, primitive.NewObjectID(), utils.CREATE, "u", nil)
		e := (*sent)[0]
		if e.subject != "Subject: New Multibanda process was created VIVO Y29 - "+c.want || e.data.ProcessType != c.want {
			t.Errorf("%s: %q / %q", c.want, e.subject, e.data.ProcessType)
		}
	}
}
