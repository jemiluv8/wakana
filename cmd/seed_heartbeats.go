package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/utilities"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/utils"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	var source, email string
	command := &cobra.Command{
		Use:   "seed-heartbeats",
		Short: "Generate a month of debug activity from captured heartbeats",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			today := time.Now().UTC().Truncate(24 * time.Hour)
			sample, err := heartbeatSample(source, today)
			if err != nil {
				return err
			}

			db, pool, err := utilities.InitDB(conf.Load(cfgFile, "0.00.01"))
			if err != nil {
				return err
			}
			defer pool.Close()

			var users []models.User
			if err := db.WithContext(cmd.Context()).Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).Limit(2).Find(&users).Error; err != nil {
				return fmt.Errorf("look up seed account: %w", err)
			}
			if len(users) != 1 {
				return fmt.Errorf("expected one existing account for %q, found %d", email, len(users))
			}

			for _, heartbeat := range sample {
				heartbeat.UserID = users[0].ID
				heartbeat.Sanitize().Hashed()
			}

			var inserted int64
			if err := db.WithContext(cmd.Context()).Transaction(func(tx *gorm.DB) error {
				result := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(sample, 250)
				inserted = result.RowsAffected
				return result.Error
			}); err != nil {
				return fmt.Errorf("insert seed heartbeats: %w", err)
			}

			cmd.Printf("Inserted %d of %d heartbeats for %s (%s through %s UTC).\n",
				inserted, len(sample), email, today.AddDate(0, 0, -30).Format(time.DateOnly), today.AddDate(0, 0, -1).Format(time.DateOnly))
			return nil
		},
	}
	command.Flags().StringVar(&source, "source", "log/payloads.ndjson", "captured heartbeat payloads")
	command.Flags().StringVar(&email, "email", "jemiluv8@gmail.com", "email of an existing debug account")
	rootCmd.AddCommand(command)
}

func heartbeatSample(source string, today time.Time) ([]*models.Heartbeat, error) {
	file, err := os.Open(source)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	byDay := make(map[time.Time][]*models.Heartbeat)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for line := 1; scanner.Scan(); line++ {
		payload := bytes.TrimSpace(scanner.Bytes())
		if len(payload) == 0 {
			continue
		}
		var entries []*models.Heartbeat
		if payload[0] != '[' {
			payload = append(append([]byte{'['}, payload...), ']')
		}
		if err := json.Unmarshal(payload, &entries); err != nil {
			return nil, fmt.Errorf("decode %s line %d: %w", source, line, err)
		}
		for _, heartbeat := range entries {
			if heartbeat == nil || heartbeat.Time.IsZero() || !heartbeat.Time.Before(today.Add(24*time.Hour)) ||
				heartbeat.Type != "file" || heartbeat.Project == "" || heartbeat.Entity == "" || heartbeat.IsPlaceholderProject() {
				continue
			}
			day := heartbeat.Time.UTC().Truncate(24 * time.Hour)
			byDay[day] = append(byDay[day], heartbeat)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", source, err)
	}

	var days []time.Time
	for day, entries := range byDay {
		if len(entries) > 1 {
			days = append(days, day)
		}
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("no recorded workdays found in %s", source)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })

	var sample []*models.Heartbeat
	seen := make(map[string]bool)
	// Walk backward through recorded workdays. Leave Sundays and alternating
	// Saturdays free while keeping the original time of day and session gaps.
	sourceDay := len(days) - 1
	for offset := 1; offset <= 30 && sourceDay >= 0; offset++ {
		target := today.AddDate(0, 0, -offset)
		if target.Weekday() == time.Sunday || (target.Weekday() == time.Saturday && offset/7%2 == 1) {
			continue
		}
		day := days[sourceDay]
		for _, heartbeat := range byDay[day] {
			heartbeat.Time = target.Add(heartbeat.Time.Sub(day))
			heartbeat.CreatedAt = heartbeat.Time
			heartbeat.Origin = "debug-seed"
			heartbeat.ClearPlaceholders()
			heartbeat.Category = heartbeat.ActivityCategory()
			// Preserve paths within the project while dropping the source home directory.
			if _, relative, ok := strings.Cut(heartbeat.Entity, "/"+heartbeat.Project+"/"); ok {
				heartbeat.Entity = relative
			} else {
				heartbeat.Entity = path.Base(heartbeat.Entity)
			}
			heartbeat.Editor, heartbeat.OperatingSystem = "", ""
			if agent, err := models.NewPluginUserAgent(heartbeat.UserAgent, ""); err == nil {
				heartbeat.Editor, heartbeat.OperatingSystem = agent.Editor, agent.OS
			} else {
				heartbeat.OperatingSystem, heartbeat.Editor, _ = utils.ParseUserAgent(heartbeat.UserAgent)
			}
			heartbeat.Machine = "debug-workstation"
			if key := heartbeat.Hashed().Hash; !seen[key] {
				seen[key] = true
				sample = append(sample, heartbeat)
			}
		}
		sourceDay--
	}
	return sample, nil
}
