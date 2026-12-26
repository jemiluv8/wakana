package view

import (
	"github.com/muety/wakapi/models"
	"time"
)

type SummaryViewModel struct {
	SharedLoggedInViewModel
	*models.Summary
	*models.SummaryParams
	AvatarURL      string
	EditorColors   map[string]string
	LanguageColors map[string]string
	OSColors       map[string]string
	RawQuery       string
	UserFirstData  time.Time
}

func (s *SummaryViewModel) WithSuccess(m string) *SummaryViewModel {
	s.SetSuccess(m)
	return s
}

func (s *SummaryViewModel) WithError(m string) *SummaryViewModel {
	s.SetError(m)
	return s
}
