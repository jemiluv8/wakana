package view

import (
	"github.com/muety/wakapi/models"
	"time"
)

type SettingsViewModel struct {
	SharedLoggedInViewModel
	LanguageMappings []*models.LanguageMapping
	Aliases          []*SettingsVMCombinedAlias
	Labels           []*SettingsVMCombinedLabel
	Projects         []string
	UserFirstData    time.Time
	SupportContact   string
	InviteLink       string
}

type SettingsVMCombinedAlias struct {
	Key    string
	Type   uint8
	Values []string
}

type SettingsVMCombinedLabel struct {
	Key    string
	Values []string
}

func (s *SettingsViewModel) WithSuccess(m string) *SettingsViewModel {
	s.SetSuccess(m)
	return s
}

func (s *SettingsViewModel) WithError(m string) *SettingsViewModel {
	s.SetError(m)
	return s
}
