package enums

var HomologationStatus_value = map[string]int{
	"IN_PROGRESS": 0,
	"APPROVED":    1,
	"REJECTED":    2,
	"FINISHED":    3,
}
var HomologationType_value = map[string]int{
	"INITIAL":     0,
	"MAINTENANCE": 1,
	"REGRESSION":  2,
	// SMR and OS Upgrade (Cambios 11-Dic, point 5) follow an approved homologation, like Maintenance.
	"SMR":        3,
	"OS_UPGRADE": 4,
}
var HomologationType_key = map[int]string{
	0: "Initial",
	1: "Maintenance",
	2: "Regression",
	3: "SMR",
	4: "OS Upgrade",
}
var HomologationPhase_value = map[string]int{
	"PLANNING":         0,
	"SAMPLE_RECEPTION": 1,
	"TEST":             2,
	"UNDER_EVALUATION": 3,
	"COMPLETE":         4,
}
var DashBoardPhase_value = map[string]int{
	"PLANNING":         0,
	"SAMPLE_RECEPTION": 1,
	"ONGOING":          2,
	"COMPLETE":         3,
}
var HomologationPhase_key = map[int]string{
	0: "Planning Date",
	1: "Sample Reception Date",
	2: "Testing Start Date",
	3: "Testing End Date",
	4: "Homologation Process Finished",
}
var TestResult_value = map[string]int{
	"NORUN": 0,
	"NA":    1,
	"PASS":  2,
	"FAIL":  3,
}

var TestFailureFrequency_value = map[string]int{
	"ALWAYS": 0,
	"RANDOM": 1,
	"ONCE":   2,
}

var TestFailureSeverity_value = map[string]int{
	"HIGH":   0,
	"MEDIUM": 1,
	"LOW":    2,
}
var MimeTypes_value = map[string]string{
	"image/gif":                ".gif",
	"text/html; charset=utf-8": ".html",
	"image/jpeg":               ".jpg",
	"application/json":         ".json",
	"application/pdf":          ".pdf",
	"image/png":                ".png",
	"image/svg+xml":            ".svg",
	"text/xml; charset=utf-8":  ".xls",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         ".xlsx",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
}
var HomologationStatus_type = map[int]string{
	0: "Ongoing",
	1: "Approved",
	2: "Rejected",
	3: "Finished",
}
var ExcelHomologationHeaders = map[string]string{
	"A1": "Client",
	"B1": "Country",
	"C1": "Brand",
	"D1": "Commercial Model",
	"E1": "Technical Model",
	"F1": "Os Version",
	"G1": "Approval Type",
	"H1": "Test Plan",
	"I1": "Project Type",
	"J1": "Status",
	"K1": "Software Version",
	"L1": "Carrier",
	"M1": "PlanningDate",
	"N1": "SampleStartDate",
	"O1": "SampleEndDate",
	"P1": "TestStartDate",
	"Q1": "TestEndDate",
	"R1": "UnderStartDate",
	"S1": "UnderEndDate",
	"T1": "CompletedDate",
	"U1": "Scope",
}
var ExcelDeviceTrackinHeaders = map[string]string{
	"A1": "Imei",
	"B1": "Brand",
	"C1": "Commercial Model",
	"D1": "Client",
	"E1": "Country",
	"F1": "Location",
	"G1": "Responsible",
	"H1": "External Responsible",
	"I1": "Tracking Date",
	"J1": "Process types",
}
var ExcelFailsHeaders = map[string]string{
	"A6": "Code",
	"B6": "Issue Overview",
	"C6": "Actual Result",
	"D6": "Expected Result",
	"E6": "Steps To Reproduce",
	"F6": "Issue Frecuency",
	"G6": "Issue Severity",
	"H6": "Hiperlinks",
}

var ExcelMultibandaHeaders = map[string]string{
	"A1":  "Company",
	"B1":  "Brand",
	"C1":  "Commercial Model",
	"D1":  "Technical Model",
	"E1":  "Software Version",
	"F1":  "Hardware Version",
	"G1":  "OS Version",
	"H1":  "Type",
	"I1":  "Evaluation Type",
	"J1":  "Phase",
	"K1":  "Status",
	"L1":  "Planning Date",
	"M1":  "Sample Start Date",
	"N1":  "Sample End Date",
	"O1":  "Test Start Date",
	"P1":  "Test End Date",
	"Q1":  "Under Start Date",
	"R1":  "Under End Date",
	"S1":  "Completed Date",
	"T1":  "Subtel Certificate Number",
	"U1":  "Comment",
	"V1":  "Need Reflash",
	"W1":  "Comments Reflash",
	"X1":  "Internal Project",
}

var ExcelShipmentControlHeaders = map[string]string{
	"A1":  "Client",
	"B1":  "Company",
	"C1":  "Country",
	"D1":  "Brand",
	"E1":  "Commercial Model",
	"F1":  "Technical Model",
	"G1":  "Platform OS",
	"H1":  "Software Version",
	"I1":  "Hardware Version",
	"J1":  "OS Version",
	"K1":  "Subtel Certificate Number",
	"L1":  "Phase",
	"M1":  "Status",
	"N1":  "Planning Date",
	"O1":  "Validation Start Date",
	"P1":  "Validation End Date",
	"Q1":  "Under Revision Start Date",
	"R1":  "Under Revision End Date",
	"S1":  "Completed Date",
	"T1":  "IMEI Quantity",
	"U1":  "Registered IMEI Count",
	"V1":  "Rework Number",
	"W1":  "OABI Certificate Number",
	"X1":  "Comment",
	"Y1":  "Registered / Requested",
}
var TestFailureSeverity_key = map[int]string{
	0: "High",
	1: "Medium",
	2: "Low",
}
var TestFailureFrequency_key = map[int]string{
	0: "Always",
	1: "Random",
	2: "Once",
}
var NotificationType_value = map[string]int{
	"COMPANY":  0,
	"INTERNAL": 1,
	"MANUAL":   2,
}

var HomologationTemplatePath = map[string]string{
	"Create": "utils/htmlMessageTemplate/createHomologation.html",
	"Phase":  "utils/htmlMessageTemplate/createHomologation.html",
}
