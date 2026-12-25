package config

import (
	"fmt"
	"strings"
)

func (c *Config) GetPgConnectionString() string {
	if c.Db.DSN != "" {
		return c.Db.DSN
	}

	sslMode := "disable"
	if c.Db.Ssl {
		sslMode = "require"
	}

	return fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=%s",
		quotePostgresValue(c.Db.Host),
		c.Db.Port,
		quotePostgresValue(c.Db.User),
		quotePostgresValue(c.Db.Name),
		quotePostgresValue(c.Db.Password),
		sslMode,
	)
}

func quotePostgresValue(value string) string {
	return "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(value) + "'"
}
