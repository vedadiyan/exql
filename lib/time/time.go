/*
 * Copyright 2025 Pouya Vedadiyan
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package time provides the functions of the library time.
package time

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// now returns the function time.now.
// Returns the current Unix timestamp in seconds.

// now returns the function time.now.
// Returns the current Unix timestamp in seconds.
func now() (string, lang.Function) {
	name := "now"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(float64(time.Now().Unix())), nil
	}
	return name, fn
}

// nowMillis returns the function time.nowMillis.
// Returns the current Unix timestamp in milliseconds.

// nowMillis returns the function time.nowMillis.
// Returns the current Unix timestamp in milliseconds.
func nowMillis() (string, lang.Function) {
	name := "nowMillis"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(float64(time.Now().UnixMilli())), nil
	}
	return name, fn
}

// nowNanos returns the function time.nowNanos.
// Returns the current Unix timestamp in nanoseconds.

// nowNanos returns the function time.nowNanos.
// Returns the current Unix timestamp in nanoseconds.
func nowNanos() (string, lang.Function) {
	name := "nowNanos"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(float64(time.Now().UnixNano())), nil
	}
	return name, fn
}

// parse returns the function time.parse.
// Parses a time string into a Unix timestamp.

// parse returns the function time.parse.
// Parses a time string into a Unix timestamp.
func parse() (string, lang.Function) {
	name := "parse"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("%s: expected 1 or 2 arguments", name)
		}
		timeStr, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: time string %w", name, err)
		}
		layout := time.RFC3339
		if len(args) == 2 {
			layoutStr, err := lib.ToString(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: layout %w", name, err)
			}
			layout = convertTimeLayout(string(layoutStr))
		}
		t, err := time.Parse(layout, string(timeStr))
		if err != nil {
			return nil, fmt.Errorf("%s: failed to parse time '%s' with layout '%s': %w", name, string(timeStr), layout, err)
		}
		return lang.NumberValue(float64(t.Unix())), nil
	}
	return name, fn
}

// toFormat returns the function time.format.
// Formats a Unix timestamp into a string.

// toFormat returns the function time.format.
// Formats a Unix timestamp into a string.
func toFormat() (string, lang.Function) {
	name := "format"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("%s: expected 1 or 2 arguments", name)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		layout := time.RFC3339
		if len(args) == 2 {
			layoutStr, err := lib.ToString(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: layout %w", name, err)
			}
			layout = convertTimeLayout(string(layoutStr))
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.StringValue(t.Format(layout)), nil
	}
	return name, fn
}

// add returns the function time.add.
// Adds seconds to a timestamp.

// add returns the function time.add.
// Adds seconds to a timestamp.
func add() (string, lang.Function) {
	name := "add"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		seconds, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: seconds %w", name, err)
		}
		return lang.NumberValue(timestamp + seconds), nil
	}
	return name, fn
}

// addDays returns the function time.addDays.
// Adds days to a timestamp.

// addDays returns the function time.addDays.
// Adds days to a timestamp.
func addDays() (string, lang.Function) {
	name := "addDays"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		days, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: days %w", name, err)
		}
		return lang.NumberValue(timestamp + (days * 86400)), nil
	}
	return name, fn
}

// addHours returns the function time.addHours.
// Adds hours to a timestamp.

// addHours returns the function time.addHours.
// Adds hours to a timestamp.
func addHours() (string, lang.Function) {
	name := "addHours"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		hours, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: hours %w", name, err)
		}
		return lang.NumberValue(timestamp + (hours * 3600)), nil
	}
	return name, fn
}

// addMinutes returns the function time.addMinutes.
// Adds minutes to a timestamp.

// addMinutes returns the function time.addMinutes.
// Adds minutes to a timestamp.
func addMinutes() (string, lang.Function) {
	name := "addMinutes"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		minutes, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: minutes %w", name, err)
		}
		return lang.NumberValue(timestamp + (minutes * 60)), nil
	}
	return name, fn
}

// diff returns the function time.diff.
// Calculates the difference between two timestamps in seconds.

// diff returns the function time.diff.
// Calculates the difference between two timestamps in seconds.
func diff() (string, lang.Function) {
	name := "diff"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		time1, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: first time %w", name, err)
		}
		time2, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: second time %w", name, err)
		}
		return lang.NumberValue(time1 - time2), nil
	}
	return name, fn
}

// diffDays returns the function time.diffDays.
// Calculates the difference between two timestamps in days.

// diffDays returns the function time.diffDays.
// Calculates the difference between two timestamps in days.
func diffDays() (string, lang.Function) {
	name := "diffDays"
	_, diff := diff()
	fn := func(args []lang.Value) (lang.Value, error) {
		diff, err := diff(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		diffNum, err := lib.ToNumber(diff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(diffNum / 86400), nil
	}
	return name, fn
}

// diffHours returns the function time.diffHours.
// Calculates the difference between two timestamps in hours.

// diffHours returns the function time.diffHours.
// Calculates the difference between two timestamps in hours.
func diffHours() (string, lang.Function) {
	name := "diffHours"
	_, diff := diff()
	fn := func(args []lang.Value) (lang.Value, error) {
		diff, err := diff(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		diffNum, err := lib.ToNumber(diff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(diffNum / 3600), nil
	}
	return name, fn
}

// diffMinutes returns the function time.diffMinutes.
// Calculates the difference between two timestamps in minutes.

// diffMinutes returns the function time.diffMinutes.
// Calculates the difference between two timestamps in minutes.
func diffMinutes() (string, lang.Function) {
	name := "diffMinutes"
	_, diff := diff()
	fn := func(args []lang.Value) (lang.Value, error) {
		diff, err := diff(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		diffNum, err := lib.ToNumber(diff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(diffNum / 60), nil
	}
	return name, fn
}

// year returns the function time.year.
// Extracts the year from a timestamp.

// year returns the function time.year.
// Extracts the year from a timestamp.
func year() (string, lang.Function) {
	name := "year"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Year())), nil
	}
	return name, fn
}

// month returns the function time.month.
// Extracts the month from a timestamp.

// month returns the function time.month.
// Extracts the month from a timestamp.
func month() (string, lang.Function) {
	name := "month"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Month())), nil
	}
	return name, fn
}

// day returns the function time.day.
// Extracts the day of month from a timestamp.

// day returns the function time.day.
// Extracts the day of month from a timestamp.
func day() (string, lang.Function) {
	name := "day"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Day())), nil
	}
	return name, fn
}

// hour returns the function time.hour.
// Extracts the hour from a timestamp.

// hour returns the function time.hour.
// Extracts the hour from a timestamp.
func hour() (string, lang.Function) {
	name := "hour"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Hour())), nil
	}
	return name, fn
}

// minute returns the function time.minute.
// Extracts the minute from a timestamp.

// minute returns the function time.minute.
// Extracts the minute from a timestamp.
func minute() (string, lang.Function) {
	name := "minute"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Minute())), nil
	}
	return name, fn
}

// second returns the function time.second.
// Extracts the second from a timestamp.

// second returns the function time.second.
// Extracts the second from a timestamp.
func second() (string, lang.Function) {
	name := "second"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Second())), nil
	}
	return name, fn
}

// weekday returns the function time.weekday.
// Gets the day of the week from a timestamp.

// weekday returns the function time.weekday.
// Gets the day of the week from a timestamp.
func weekday() (string, lang.Function) {
	name := "weekday"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.Weekday())), nil
	}
	return name, fn
}

// yearday returns the function time.yearday.
// Gets the day of the year from a timestamp.

// yearday returns the function time.yearday.
// Gets the day of the year from a timestamp.
func yearday() (string, lang.Function) {
	name := "yearday"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		return lang.NumberValue(float64(t.YearDay())), nil
	}
	return name, fn
}

// week returns the function time.week.
// Gets the ISO week number from a timestamp.

// week returns the function time.week.
// Gets the ISO week number from a timestamp.
func week() (string, lang.Function) {
	name := "week"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		_, week := t.ISOWeek()
		return lang.NumberValue(float64(week)), nil
	}
	return name, fn
}

// startOfDay returns the function time.startOfDay.
// Gets the timestamp for the start of the day (00:00:00).

// startOfDay returns the function time.startOfDay.
// Gets the timestamp for the start of the day (00:00:00).
func startOfDay() (string, lang.Function) {
	name := "startOfDay"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		startOfDay := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return lang.NumberValue(float64(startOfDay.Unix())), nil
	}
	return name, fn
}

// toEndOfDay returns the function time.endOfDay.
// Gets the timestamp for the end of the day (23:59:59).

// toEndOfDay returns the function time.endOfDay.
// Gets the timestamp for the end of the day (23:59:59).
func toEndOfDay() (string, lang.Function) {
	name := "endOfDay"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, time.UTC)
		return lang.NumberValue(float64(endOfDay.Unix())), nil
	}
	return name, fn
}

// startOfWeek returns the function time.startOfWeek.
// Gets the timestamp for the start of the week (Monday 00:00:00).

// startOfWeek returns the function time.startOfWeek.
// Gets the timestamp for the start of the week (Monday 00:00:00).
func startOfWeek() (string, lang.Function) {
	name := "startOfWeek"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		days := int(t.Weekday())
		if days == 0 {
			days = 7
		}
		days--
		startOfWeek := t.AddDate(0, 0, -days)
		startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, time.UTC)
		return lang.NumberValue(float64(startOfWeek.Unix())), nil
	}
	return name, fn
}

// startOfMonth returns the function time.startOfMonth.
// Gets the timestamp for the start of the month (1st day 00:00:00).

// startOfMonth returns the function time.startOfMonth.
// Gets the timestamp for the start of the month (1st day 00:00:00).
func startOfMonth() (string, lang.Function) {
	name := "startOfMonth"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		startOfMonth := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		return lang.NumberValue(float64(startOfMonth.Unix())), nil
	}
	return name, fn
}

// startOfYear returns the function time.startOfYear.
// Gets the timestamp for the start of the year (January 1st 00:00:00).

// startOfYear returns the function time.startOfYear.
// Gets the timestamp for the start of the year (January 1st 00:00:00).
func startOfYear() (string, lang.Function) {
	name := "startOfYear"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		startOfYear := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		return lang.NumberValue(float64(startOfYear.Unix())), nil
	}
	return name, fn
}

// isWeekend returns the function time.isWeekend.
// Checks if a timestamp falls on a weekend.

// isWeekend returns the function time.isWeekend.
// Checks if a timestamp falls on a weekend.
func isWeekend() (string, lang.Function) {
	name := "isWeekend"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		weekday := t.Weekday()
		return lang.BoolValue(weekday == time.Saturday || weekday == time.Sunday), nil
	}
	return name, fn
}

// isLeapYear returns the function time.isLeapYear.
// Checks if the year of a timestamp is a leap year.

// isLeapYear returns the function time.isLeapYear.
// Checks if the year of a timestamp is a leap year.
func isLeapYear() (string, lang.Function) {
	name := "isLeapYear"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		year := t.Year()
		return lang.BoolValue((year%4 == 0 && year%100 != 0) || (year%400 == 0)), nil
	}
	return name, fn
}

// daysInMonth returns the function time.daysInMonth.
// Returns the number of days in the month of a timestamp.

// daysInMonth returns the function time.daysInMonth.
// Returns the number of days in the month of a timestamp.
func daysInMonth() (string, lang.Function) {
	name := "daysInMonth"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		nextMonth := t.AddDate(0, 1, 0)
		firstOfNextMonth := time.Date(nextMonth.Year(), nextMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
		lastOfThisMonth := firstOfNextMonth.AddDate(0, 0, -1)
		return lang.NumberValue(float64(lastOfThisMonth.Day())), nil
	}
	return name, fn
}

// age returns the function time.age.
// Calculates age in years between two timestamps.

// age returns the function time.age.
// Calculates age in years between two timestamps.
func age() (string, lang.Function) {
	name := "age"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("%s: expected 1 or 2 arguments", name)
		}
		birthTimestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: birth timestamp %w", name, err)
		}
		currentTimestamp := float64(time.Now().Unix())
		if len(args) == 2 {
			currentTimestamp, err = lib.ToNumber(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: current timestamp %w", name, err)
			}
		}
		birth := time.Unix(int64(birthTimestamp), 0).UTC()
		current := time.Unix(int64(currentTimestamp), 0).UTC()
		years := current.Year() - birth.Year()
		if current.Month() < birth.Month() || (current.Month() == birth.Month() && current.Day() < birth.Day()) {
			years--
		}
		return lang.NumberValue(float64(years)), nil
	}
	return name, fn
}

// toTimezone returns the function time.toTimezone.
// Converts a UTC timestamp to a specific timezone.

// toTimezone returns the function time.toTimezone.
// Converts a UTC timestamp to a specific timezone.
func toTimezone() (string, lang.Function) {
	name := "toTimezone"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		timezone, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: timezone %w", name, err)
		}
		t := time.Unix(int64(timestamp), 0).UTC()
		if string(timezone) == "UTC" || string(timezone) == "" {
			return lang.NumberValue(timestamp), nil
		}
		loc, err := time.LoadLocation(string(timezone))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid timezone '%s': %w", name, string(timezone), err)
		}
		localTime := t.In(loc)
		return lang.NumberValue(float64(localTime.Unix())), nil
	}
	return name, fn
}

// toFromTimezone returns the function time.fromTimezone.
// Converts a timestamp from a specific timezone to UTC.

// toFromTimezone returns the function time.fromTimezone.
// Converts a timestamp from a specific timezone to UTC.
func toFromTimezone() (string, lang.Function) {
	name := "fromTimezone"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		timestamp, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: timestamp %w", name, err)
		}
		timezone, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: timezone %w", name, err)
		}
		if string(timezone) == "UTC" || string(timezone) == "" {
			return lang.NumberValue(timestamp), nil
		}
		loc, err := time.LoadLocation(string(timezone))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid timezone '%s': %w", name, string(timezone), err)
		}
		localTime := time.Unix(int64(timestamp), 0).In(loc)
		utcTime := localTime.UTC()
		return lang.NumberValue(float64(utcTime.Unix())), nil
	}
	return name, fn
}

// sleep returns the function time.sleep.
// Pauses execution for a specified number of seconds.

// sleep returns the function time.sleep.
// Pauses execution for a specified number of seconds.
func sleep() (string, lang.Function) {
	name := "sleep"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		seconds, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: seconds %w", name, err)
		}
		if seconds < 0 {
			return nil, errors.New("sleep: seconds cannot be negative")
		}
		duration := time.Duration(seconds * float64(time.Second))
		time.Sleep(duration)
		return lang.BoolValue(true), nil
	}
	return name, fn
}

// validate returns the function time.validate.
// Validates if a string can be parsed as a valid time.

// validate returns the function time.validate.
// Validates if a string can be parsed as a valid time.
func validate() (string, lang.Function) {
	name := "validate"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("%s: expected 1 or 2 arguments", name)
		}
		timeStr, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: time string %w", name, err)
		}
		layout := time.RFC3339
		if len(args) == 2 {
			layoutStr, err := lib.ToString(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: layout %w", name, err)
			}
			layout = convertTimeLayout(string(layoutStr))
		}
		_, err = time.Parse(layout, string(timeStr))
		return lang.BoolValue(err == nil), nil
	}
	return name, fn
}

// rrange returns the function time.range.
// Creates a range of timestamps with specified step.

// rrange returns the function time.range.
// Creates a range of timestamps with specified step.
func rrange() (string, lang.Function) {
	name := "range"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 3 {
			return nil, lib.ArgumentError(name, 3)
		}
		start, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: start %w", name, err)
		}
		end, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: end %w", name, err)
		}
		step, err := lib.ToNumber(args[2])
		if err != nil {
			return nil, fmt.Errorf("%s: step %w", name, err)
		}
		if step <= 0 {
			return nil, errors.New("range: step must be positive")
		}
		if start > end {
			return nil, errors.New("range: start must be less than or equal to end")
		}
		var result lang.ListValue
		for current := start; current <= end; current += step {
			result = append(result, lang.NumberValue(current))
		}
		return result, nil
	}
	return name, fn
}

// convertTimeLayout returns the layout of Go for a name such as RFC3339.
func convertTimeLayout(layout string) string {
	layout = strings.ReplaceAll(layout, "YYYY", "2006")
	layout = strings.ReplaceAll(layout, "YY", "06")
	layout = strings.ReplaceAll(layout, "MM", "01")
	layout = strings.ReplaceAll(layout, "DD", "02")
	layout = strings.ReplaceAll(layout, "HH", "15")
	layout = strings.ReplaceAll(layout, "mm", "04")
	layout = strings.ReplaceAll(layout, "ss", "05")
	layout = strings.ReplaceAll(layout, "SSS", "000")
	switch layout {
	case "ISO8601":
		return time.RFC3339
	case "RFC3339":
		return time.RFC3339
	case "RFC822":
		return time.RFC822
	case "RFC850":
		return time.RFC850
	case "RFC1123":
		return time.RFC1123
	case "RFC1123Z":
		return time.RFC1123Z
	case "RFC3339Nano":
		return time.RFC3339Nano
	case "Kitchen":
		return time.Kitchen
	case "Stamp":
		return time.Stamp
	case "StampMilli":
		return time.StampMilli
	case "StampMicro":
		return time.StampMicro
	case "StampNano":
		return time.StampNano
	default:
		return layout
	}
}

// timeFunctions lists the functions of this library.
var timeFunctions = []func() (string, lang.Function){
	now,
	nowMillis,
	nowNanos,
	parse,
	toFormat,
	add,
	addDays,
	addHours,
	addMinutes,
	diff,
	diffDays,
	diffHours,
	diffMinutes,
	year,
	month,
	day,
	hour,
	minute,
	second,
	weekday,
	yearday,
	week,
	startOfDay,
	toEndOfDay,
	startOfWeek,
	startOfMonth,
	startOfYear,
	isWeekend,
	isLeapYear,
	daysInMonth,
	age,
	toTimezone,
	toFromTimezone,
	sleep,
	validate,
	rrange,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range timeFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
