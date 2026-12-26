package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeartbeatTimestampFormats(t *testing.T) {
	want := time.Date(2026, 7, 22, 0, 30, 0, 125000000, time.UTC)
	var firstHash string
	for _, value := range []string{
		`1784680200.125`, `"1784680200.125"`, `1.784680200125e9`,
		`"2026-07-22T02:30:00.125+02:00"`, `"2026-07-21T20:30:00.125-04:00"`,
		`1784680200.125999999`,
	} {
		var heartbeat Heartbeat
		require.NoError(t, json.Unmarshal([]byte(`{"time":`+value+`,"created_at":`+value+`}`), &heartbeat))
		heartbeat.Hashed()
		require.Equal(t, want, heartbeat.Time, value)
		require.Equal(t, want, heartbeat.CreatedAt, value)
		if firstHash == "" {
			firstHash = heartbeat.Hash
		}
		require.Equal(t, firstHash, heartbeat.Hash, value)
	}
	for _, invalid := range []string{`null`, `"NaN"`, `"Inf"`, `"1/2"`, `1e100`, `"2026-07-22T02:30:00"`} {
		var heartbeat Heartbeat
		require.Error(t, json.Unmarshal([]byte(`{"time":`+invalid+`}`), &heartbeat), invalid)
	}
}

func TestHeartbeat_Valid_Success(t *testing.T) {
	sut := &Heartbeat{
		User: &User{
			ID: "johndoe@example.org",
		},
		UserID: "johndoe@example.org",
		Time:   time.Now(),
	}
	assert.True(t, sut.Valid())
}

func TestHeartbeat_Valid_MissingUser(t *testing.T) {
	sut := &Heartbeat{
		Time: time.Now(),
	}
	assert.False(t, sut.Valid())
}

func TestHeartbeat_Augment(t *testing.T) {
	testMappings := map[string]string{
		"py":        "Python3",
		"foo":       "Foo Script",
		"php":       "PHP 8",
		"blade.php": "Blade",
	}

	sut1, sut2, sut3 := &Heartbeat{
		Entity:   "~/dev/file.py",
		Language: "Python",
	}, &Heartbeat{
		Entity:   "~/dev/file.blade.php",
		Language: "unknown",
	}, &Heartbeat{
		Entity:   "~/dev/file.php",
		Language: "PHP",
	}

	sut1.Augment(testMappings)
	sut2.Augment(testMappings)
	sut3.Augment(testMappings)

	assert.Equal(t, "Python3", sut1.Language)
	assert.Equal(t, "Blade", sut2.Language)
	assert.Equal(t, "PHP 8", sut3.Language)
}

func TestHeartbeat_GetKey(t *testing.T) {
	sut := &Heartbeat{
		Project: "wakapi",
	}

	assert.Equal(t, "wakapi", sut.GetKey(SummaryProject))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(SummaryOS))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(SummaryMachine))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(SummaryCategory))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(SummaryLanguage))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(SummaryEditor))
	assert.Equal(t, UnknownSummaryKey, sut.GetKey(255))
}

func TestHeartbeat_Hashed(t *testing.T) {
	var sut1, sut2 *Heartbeat

	// same hash if only non-hashed fields are different
	sut1 = &Heartbeat{Entity: "file1", Editor: "vscode", Time: time.Unix(1673810732, 0)}
	sut2 = &Heartbeat{Entity: "file1", Editor: "goland", Time: time.Unix(1673810732, 0)}
	assert.Equal(t, sut1.Hashed().Hash, sut2.Hashed().Hash)

	// different hash if time is different
	sut1 = &Heartbeat{Entity: "file1", Editor: "vscode", Time: time.Unix(1673810732, 0)}
	sut2 = &Heartbeat{Entity: "file1", Editor: "goland", Time: time.Unix(1673810733, 0)}
	assert.NotEqual(t, sut1.Hashed().Hash, sut2.Hashed().Hash)

	// different hash if any other hashed field is different
	sut1 = &Heartbeat{Entity: "file1", Editor: "vscode", Time: time.Unix(1673810732, 0)}
	sut2 = &Heartbeat{Entity: "file2", Editor: "goland", Time: time.Unix(1673810732, 0)}
	assert.NotEqual(t, sut1.Hashed().Hash, sut2.Hashed().Hash)
}

func TestHeartbeat_Hashed_NoCollision(t *testing.T) {
	hashes := map[string]bool{}

	for i := 0; i < 2500; i++ {
		sut := &Heartbeat{
			UserID:   "gopher",
			Entity:   "~/dev/wakapi",
			Type:     "file",
			Category: "coding",
			Project:  "wakapi",
			Branch:   "master",
			Language: "go",
			IsWrite:  false,
			Time:     time.Unix(1673810732+int64(i), 0),
		}
		assert.NotContains(t, hashes, sut.Hashed().Hash)
		hashes[sut.Hash] = true
	}
}

func TestHeartbeat_Unmarshal_IgnoreID(t *testing.T) {
	raw1 := "{\n    \"branch\":\"<<LAST_BRANCH>>\",\n    \"entity\":\"https://wakana.io\",\n    \"id\":\"f3647f89-e255-4dd1-8fcd-e20ba8f1709b\",\n    \"project\":\"<<LAST_PROJECT>>\",\n    \"time\":\"1728422364.044\",\n    \"type\":\"domain\",\n    \"userAgent\":\"Chrome/129.0.0.0 mac_x86-64 chrome-wakatime/4.0.6\"\n  }"
	raw2 := "{\n    \"branch\":\"<<LAST_BRANCH>>\",\n    \"entity\":\"https://wakana.io\",\n    \"id\":14,\n    \"project\":\"<<LAST_PROJECT>>\",\n    \"time\":\"1728422364.044\",\n    \"type\":\"domain\",\n    \"userAgent\":\"Chrome/129.0.0.0 mac_x86-64 chrome-wakatime/4.0.6\"\n  }"

	var parsed Heartbeat
	var err error

	// parse with string id
	err = json.Unmarshal([]byte(raw1), &parsed)
	assert.Nil(t, err)
	assert.Equal(t, uint64(0), parsed.ID)

	// parse with int id
	err = json.Unmarshal([]byte(raw2), &parsed)
	assert.Nil(t, err)
	assert.Equal(t, uint64(0), parsed.ID)

	parsed.ID = 14
	raw3, err := json.Marshal(parsed)
	assert.Nil(t, err)
	assert.NotContains(t, raw3, "\"id\":")
}
