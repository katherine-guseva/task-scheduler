package nextdate

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	var interval int
	if repeat == "" {
		return "", errors.New("incorrect repeat format")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", errors.New("parsing error")
	}

	slice := strings.Split(repeat, " ")
	if len(slice) == 0 {
		return "", errors.New("incorrect repeat format")
	}

	switch slice[0] {
	case "y":
		if len(slice) != 1 {
			return "", errors.New("incorrect format for y")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if AfterNow(date, now) {
				break
			}
		}
	case "d":
		if len(slice) != 2 {
			return "", errors.New("incorrect format for d")
		}

		interval, err = strconv.Atoi(slice[1])
		if err != nil {
			return "", errors.New("incorrect format")
		}

		if interval < 1 || interval > 400 {
			return "", errors.New("the number of days cannot be less than 1 and more than 400")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if AfterNow(date, now) {
				break
			}
		}
	default:
		return "", errors.New("incorrect repeat format")
	}

	return date.Format(DateFormat), nil
}

func AfterNow(date, now time.Time) bool {
	return date.Format(DateFormat) > now.Format(DateFormat)
}
