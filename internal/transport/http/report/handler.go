package report

type ReportHandler struct {
	reportApp ReportApp
}

func NewReportHandler(reportApp ReportApp) *ReportHandler {
	return &ReportHandler{reportApp: reportApp}
}
