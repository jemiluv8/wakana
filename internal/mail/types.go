package mail

import (
	"github.com/muety/wakapi/models"
)

type LoginOtpTplData struct {
	Otp        string
	ExpiryTime string
}

type ImportNotificationTplData struct {
	FrontendUri   string
	Duration      string
	NumHeartbeats int
}

type WakatimeFailureNotificationNotificationTplData struct {
	FrontendUri string
	NumFailures int
}

type ReportTplData struct {
	Report *models.Report
}
