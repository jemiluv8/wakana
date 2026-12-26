package helpers

import (
	"errors"
	"net/url"
	"strconv"
	"time"

	summarytypes "github.com/muety/wakapi/types"
)

func ParseDurationOptions(params url.Values) (summarytypes.DurationOptions, error) {
	var options summarytypes.DurationOptions
	if value := params.Get("timeout"); value != "" {
		minutes, err := strconv.ParseInt(value, 10, 64)
		const maxMinutes = int64((1<<63 - 1) / time.Minute)
		if err != nil || minutes <= 0 || minutes > maxMinutes {
			return options, errors.New("timeout must be a positive integer in minutes")
		}
		options.Timeout = time.Duration(minutes) * time.Minute
	}
	if value := params.Get("writes_only"); value != "" {
		writesOnly, err := strconv.ParseBool(value)
		if err != nil {
			return options, errors.New("writes_only must be a boolean")
		}
		options.WritesOnly = writesOnly
	}
	return options, nil
}
