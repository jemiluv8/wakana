package config

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_IsDev(t *testing.T) {
	assert.True(t, IsDev("dev"))
	assert.True(t, IsDev("development"))
	assert.False(t, IsDev("prod"))
	assert.False(t, IsDev("production"))
	assert.False(t, IsDev("anything else"))
}

func TestPostgresConnectionString(t *testing.T) {
	cfg := &Config{Db: dbConfig{
		Host:     "test_host",
		Port:     9999,
		User:     "test_user",
		Password: `test password'\value`,
		Name:     "test name",
	}}

	conn, err := pgx.ParseConfig(cfg.GetPgConnectionString())
	require.NoError(t, err)
	assert.Equal(t, cfg.Db.Host, conn.Host)
	assert.Equal(t, uint16(cfg.Db.Port), conn.Port)
	assert.Equal(t, cfg.Db.User, conn.User)
	assert.Equal(t, cfg.Db.Password, conn.Password)
	assert.Equal(t, cfg.Db.Name, conn.Database)
	assert.Nil(t, conn.TLSConfig)

	cfg.Db.Ssl = true
	conn, err = pgx.ParseConfig(cfg.GetPgConnectionString())
	require.NoError(t, err)
	assert.NotNil(t, conn.TLSConfig)
}

func TestPostgresDSNOverridesConnectionFields(t *testing.T) {
	const dsn = "postgres://user@db.example.test/wakana?sslmode=require"
	cfg := &Config{Db: dbConfig{DSN: dsn, Host: "localhost", Port: 5432}}
	assert.Equal(t, dsn, cfg.GetPgConnectionString())
}
