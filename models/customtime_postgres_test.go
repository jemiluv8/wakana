package models

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func TestCustomTimePostgresRoundTrip(t *testing.T) {
	instant := time.Date(2026, time.July, 22, 0, 30, 0, 500000000, time.UTC)
	payload := []byte(`{"time":1784680200.5}`)
	codecs := pgtype.NewMap()

	for _, zone := range []string{"UTC", "Europe/Berlin"} {
		t.Run(zone, func(t *testing.T) {
			// CustomTime.Value uses time.Unix, which uses the process location.
			// Keep these subtests sequential and restore it after each case.
			location, err := time.LoadLocation(zone)
			require.NoError(t, err)
			previous := time.Local
			time.Local = location
			t.Cleanup(func() { time.Local = previous })

			var heartbeat Heartbeat
			require.NoError(t, json.Unmarshal(payload, &heartbeat))
			require.True(t, heartbeat.Time.T().Equal(instant))

			heartbeatSchema, err := schema.Parse(&heartbeat, &sync.Map{}, schema.NamingStrategy{})
			require.NoError(t, err)
			field := heartbeatSchema.LookUpField("Time")
			require.Equal(t, "timestamptz(3)", heartbeat.Time.GormDBDataType(nil, field))

			wire, err := codecs.Encode(pgtype.TimestamptzOID, pgtype.BinaryFormatCode, heartbeat.Time, nil)
			require.NoError(t, err)
			var read CustomTime
			require.NoError(t, codecs.Scan(pgtype.TimestamptzOID, pgtype.BinaryFormatCode, wire, &read))
			require.Equal(t, instant, read.T().UTC())
		})
	}
}
