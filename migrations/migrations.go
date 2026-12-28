package migrations

import (
	"sort"
	"strings"

	"log/slog"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
)

type migrationFunc struct {
	f    func(db *gorm.DB, cfg *config.Config) error
	name string
}

type migrationFuncs []migrationFunc

var (
	preMigrations  migrationFuncs
	postMigrations migrationFuncs
)

func migrateSchema(db *gorm.DB, cfg *config.Config) error {
	if err := migrateActivityTimestamps(db); err != nil {
		return err
	}
	for _, model := range []any{
		&models.User{},
		&models.Organization{},
		&models.OrganizationMember{},
		&models.OrganizationInvitation{},
		&models.KeyStringValue{},
		&models.Alias{},
		// AutoMigrate adds nullable line-change columns. Before AI attribution,
		// recorded line changes were human. Existing rows without counts stay NULL.
		&models.Heartbeat{},
		&models.Summary{},
		&models.SummaryItem{},
		&models.LanguageMapping{},
		&models.ProjectLabel{},
		&models.Diagnostics{},
		&models.LeaderboardItem{},
		&models.UserOauth{},
		&models.PluginUserAgent{},
		&models.Client{},
		&models.Invoice{},
		&models.OTP{},
		&models.UserReportSent{},
	} {
		if err := db.AutoMigrate(model); err != nil && !cfg.Db.AutoMigrateFailSilently {
			return err
		}
	}
	// AutoMigrate leaves removed model fields in existing tables.
	return db.Exec("ALTER TABLE organizations DROP COLUMN IF EXISTS timezone").Error
}

func registerPreMigration(f migrationFunc) {
	preMigrations = append(preMigrations, f)
}

func registerPostMigration(f migrationFunc) {
	postMigrations = append(postMigrations, f)
}

func Run(db *gorm.DB, cfg *config.Config) {
	RunPreMigrations(db, cfg)
	RunSchemaMigrations(db, cfg)
	RunPostMigrations(db, cfg)
}

func RunSchemaMigrations(db *gorm.DB, cfg *config.Config) {
	if err := migrateSchema(db, cfg); err != nil {
		config.Log().Fatal("migration failed", "error", err)
	}
}

func RunPreMigrations(db *gorm.DB, cfg *config.Config) {
	sort.Sort(preMigrations)

	for _, m := range preMigrations {
		slog.Info("potentially running migration", "name", m.name)
		if err := m.f(db, cfg); err != nil {
			config.Log().Fatal("migration failed", "name", m.name, "error", err)
		}
	}
}

func RunPostMigrations(db *gorm.DB, cfg *config.Config) {
	sort.Sort(postMigrations)

	for _, m := range postMigrations {
		slog.Info("potentially running migration", "name", m.name)
		if err := m.f(db, cfg); err != nil {
			config.Log().Fatal("migration failed", "name", m.name, "error", err)
		}
	}
}

func (m migrationFuncs) Len() int {
	return len(m)
}

func (m migrationFuncs) Less(i, j int) bool {
	return strings.Compare(m[i].name, m[j].name) < 0
}

func (m migrationFuncs) Swap(i, j int) {
	m[i], m[j] = m[j], m[i]
}
