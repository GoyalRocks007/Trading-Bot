package utils

import (
	"os"
	"time"
	"trading-bot/logger"

	"go.uber.org/zap"
)

const (
	DDMMYYYYSlashLayout = "02/01/2006"
)

func GetLoc() (*time.Location, error) {
	loc, err := time.LoadLocation(os.Getenv("TIME_ZONE"))
	if err != nil {
		logger.Log.Error("Error loading time zone:", zap.Error(err))
		return nil, err
	}
	return loc, nil
}

func GetCurrentLocalTime() (time.Time, error) {
	loc, err := GetLoc()
	if err != nil {
		logger.Log.Error("Couldn't get current local time", zap.Error(err))
		return time.Now(), err
	}
	return time.Now().In(loc), nil
}

func WithinMarketHours() bool {
	now, err := GetCurrentLocalTime()

	if err != nil {
		logger.Log.Warn("Couldn't get current local time, proceeding with default local time of the server", zap.Error(err))
	}

	// before market open
	if now.Hour() < 9 || (now.Hour() == 9 && now.Minute() < 15) {
		return false
	}

	// after market close
	if now.Hour() > 15 || (now.Hour() == 15 && now.Minute() >= 15) {
		return false
	}

	return true
}

func GetParticularLocalTime(hr int, min int) (time.Time, error) {
	now, err := GetCurrentLocalTime()
	if err != nil {
		logger.Log.Warn("Couldn't get current local time, proceeding with default local time of the server", zap.Error(err))
	}
	loc, err := GetLoc()
	if err != nil {
		logger.Log.Warn("Couldn't get location, proceeding with default location of the server", zap.Error(err))
		return time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			hr, min, 0, 0, time.Local), err
	}

	t := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		hr, min, 0, 0,
		loc,
	)
	return t, nil
}

func GetLocalTimeFromDateAndTime(date string, hr int, min int) (time.Time, error) {
	dateTime, err := time.Parse(DDMMYYYYSlashLayout, date)
	if err != nil {
		logger.Log.Error("Error parsing date", zap.Error(err))
		return time.Time{}, err
	}
	loc, err := GetLoc()
	if err != nil {
		logger.Log.Warn("Couldn't get location, proceeding with default location of the server", zap.Error(err))
		return time.Date(
			dateTime.Year(),
			dateTime.Month(),
			dateTime.Day(),
			hr, min, 0, 0, time.Local), err
	}

	t := time.Date(
		dateTime.Year(),
		dateTime.Month(),
		dateTime.Day(),
		hr, min, 0, 0,
		loc,
	)
	return t, nil
}
