package exifutil

import (
	"os"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

func GetDateTime(path string) (time.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		return time.Time{}, err
	}
	defer f.Close()

	data, err := exif.Decode(f)
	if err != nil {
		return time.Time{}, err
	}

	ts, err := data.DateTime()
	if err != nil {
		return time.Time{}, err
	}

	return ts, nil
}
