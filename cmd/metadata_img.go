package cmd

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

func imgMetadata(name string, m map[string]string) {
	f, err := os.Open(name)
	if err != nil {
		return
	}
	defer func() {
		_ = f.Close()
	}()

	imgMD, err := exif.Decode(f)
	if err != nil {
		return
	}

	if datetime, err := imgMD.DateTime(); err == nil {
		m["create_date"] = datetime.Format(time.DateOnly)
		m["create_time"] = datetime.Format(time.TimeOnly)
	}
	if lat, long, err := imgMD.LatLong(); err == nil {
		m["latitute"] = strconv.FormatFloat(lat, 'f', -1, 64)
		m["longitude"] = strconv.FormatFloat(long, 'f', -1, 64)
	}

	// pixel dimensions, resolution and megapixel
	pixelXDimension, errX := imgMD.Get(exif.PixelXDimension)
	pixelYDimension, errY := imgMD.Get(exif.PixelYDimension)
	if errX == nil && errY == nil {
		x := pixelXDimension.String()
		y := pixelYDimension.String()
		m["pixel_x_dimension"] = x
		m["pixel_y_dimension"] = y
		m["resolution"] = fmt.Sprintf("%sx%s", x, y)
		mp, err := calcMP(x, y)
		if err == nil {
			m["megapixel"] = mp
		}
	}

	if fNumber, err := imgMD.Get(exif.FNumber); err == nil {
		apertureStr, err := rationalToDecimal(stripDoubleQuotes(fNumber.String()), 1)
		if err == nil {
			m["aperture"] = apertureStr
		}
	}

	if focalLength, err := imgMD.Get(exif.FocalLength); err == nil {
		focalLengthStr, err := rationalToDecimal(stripDoubleQuotes(focalLength.String()), 0)
		if err == nil {
			m["focal_length"] = focalLengthStr
		}
	}

	// fields that require minimum processing
	fields := []struct {
		mapKey string
		val    exif.FieldName
	}{
		{"make", exif.Make},
		{"model", exif.Model},
		{"lens_make", exif.LensMake},
		{"lens_model", exif.LensModel},
		{"exposure", exif.ExposureTime},
		{"exposure_bias", exif.ExposureBiasValue},
		{"focal_length_35mm", exif.FocalLengthIn35mmFilm},
		{"iso", exif.ISOSpeedRatings},
	}
	for _, field := range fields {
		if tag, err := imgMD.Get(field.val); err == nil {
			m[field.mapKey] = stripDoubleQuotes(tag.String())
		}
	}
}

func stripDoubleQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func rationalToDecimal(rational string, prec int) (string, error) {
	before, after, found := strings.Cut(rational, "/")
	if !found {
		return "", errors.New("fail")
	}
	dividend, err := strconv.Atoi(before)
	if err != nil {
		return "", errors.New("fail")
	}
	divisor, err := strconv.Atoi(after)
	if err != nil {
		return "", errors.New("fail")
	}
	result := float64(dividend) / float64(divisor)
	return strconv.FormatFloat(result, 'f', prec, 64), nil
}

func calcMP(width, height string) (string, error) {
	w, err := strconv.Atoi(width)
	if err != nil {
		return "", errors.New("fail")
	}
	h, err := strconv.Atoi(height)
	if err != nil {
		return "", errors.New("fail")
	}
	mp := float64(w*h) / (1000.0 * 1000.0)
	prec := 1
	if mp >= 10.0 {
		// round to closest integer if mp larger than 10
		prec = 0
	}
	return strconv.FormatFloat(mp, 'f', prec, 64), nil
}
