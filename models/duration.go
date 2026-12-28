package models

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Duration struct {
	UserID          string        `json:"-"`
	Time            CustomTime    `json:"-"`
	Duration        time.Duration `json:"-"`
	Project         string        `json:"project,omitempty"`
	Language        string        `json:"language,omitempty"`
	Editor          string        `json:"editor,omitempty"`
	OperatingSystem string        `json:"operating_system,omitempty"`
	Machine         string        `json:"machine,omitempty"`
	Category        string        `json:"category,omitempty"`
	Branch          string        `json:"branch,omitempty"`
	Entity          string        `json:"entity,omitempty"`
	NumHeartbeats   int           `json:"-"`
	Color           *string       `json:"color"`
}

func (d *Duration) MarshalJSON() ([]byte, error) {
	type Alias Duration
	stamp := float64(d.Time.T().Unix()) + float64(d.Time.T().Nanosecond())/float64(time.Second)
	return json.Marshal(&struct {
		Time     float64 `json:"time"`
		Duration float64 `json:"duration"`
		*Alias
	}{
		Time:     stamp,
		Duration: d.Duration.Seconds(),
		Alias:    (*Alias)(d),
	})
}

func (d *Duration) GetKey(t uint8) (key string) {
	switch t {
	case SummaryProject:
		key = d.Project
	case SummaryEditor:
		key = d.Editor
	case SummaryLanguage:
		key = d.Language
	case SummaryOS:
		key = d.OperatingSystem
	case SummaryMachine:
		key = d.Machine
	case SummaryBranch:
		key = d.Branch
	case SummaryEntity:
		key = d.Entity
	case SummaryCategory:
		key = d.Category
	}

	if key == "" {
		key = UnknownSummaryKey
	}

	return key
}

type SummariesGrandTotal struct {
	Digital      string  `json:"digital"`
	Hours        int     `json:"hours"`
	Minutes      int     `json:"minutes"`
	Text         string  `json:"text"`
	TotalSeconds float64 `json:"total_seconds"`
}

type DurationResult struct {
	ReportingToday string               `json:"reporting_today"`
	Data           Durations            `json:"data"`
	Start          time.Time            `json:"start"`
	End            time.Time            `json:"end"`
	Timezone       string               `json:"timezone"`
	GrandTotal     *SummariesGrandTotal `json:"grand_total"`
}

func (d *DurationResult) TotalTime() time.Duration {
	var total time.Duration
	for _, item := range d.Data {
		total += item.Duration
	}
	return total
}

type Durations []*Duration

func (durations Durations) TotalTime() time.Duration {
	var total time.Duration
	for _, item := range durations {
		total += item.Duration
	}
	return total
}

func (durations Durations) GrandTotal() *SummariesGrandTotal {
	durationTotal := durations.TotalTime()
	d := durationTotal.Round(time.Minute)

	totalSeconds := durationTotal.Round(time.Second).Seconds()
	hours := int(d / time.Hour)
	minutes := int((d % time.Hour) / time.Minute)

	digital := fmt.Sprintf("%02d:%02d", hours, minutes)
	text := fmt.Sprintf("%d hrs %d mins", hours, minutes)

	return &SummariesGrandTotal{
		Digital:      digital,
		Hours:        hours,
		Minutes:      minutes,
		Text:         text,
		TotalSeconds: totalSeconds,
	}
}

func (d Durations) Len() int {
	return len(d)
}

func (d Durations) Less(i, j int) bool {
	return d[i].Time.T().Before(d[j].Time.T())
}

func (d Durations) Swap(i, j int) {
	d[i], d[j] = d[j], d[i]
}

func (d Durations) TotalNumHeartbeats() int {
	var total int
	for _, e := range d {
		total += e.NumHeartbeats
	}
	return total
}

func (d Durations) Sorted() Durations {
	sort.Sort(d)
	return d
}

func (d *Durations) First() *Duration {
	// assumes slice to be sorted
	if d.Len() == 0 {
		return nil
	}
	return (*d)[0]
}

func (d *Durations) Last() *Duration {
	// assumes slice to be sorted
	if d.Len() == 0 {
		return nil
	}
	return (*d)[d.Len()-1]
}
