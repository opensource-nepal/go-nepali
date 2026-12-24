// Package nepalitime represents Bikram Sambat (BS) dates and times in Asia/Kathmandu.
//
// Use [Date] or [Parse] for BS dates, [FromEnglishTime] for an existing
// [time.Time], and [Now] for the current time in Nepal. To compare instants
// or do arithmetic, use [NepaliTime.GetEnglishTime].
package nepalitime

import (
	"fmt"
	"time"
)

// NepaliTime pairs a BS date with its Gregorian time in Nepal.
// Construct a value with [Date], [Parse], [FromEnglishTime] or [Now].
type NepaliTime struct {
	// note that these members represent nepali values
	year        int
	month       int
	day         int
	englishTime *time.Time
}

// String returns the BS date and local time to the second, as in "2079-10-06 01:00:05".
func (obj *NepaliTime) String() string {
	h, m, s := obj.Clock()
	return fmt.Sprintf(
		"%d-%s-%s %s:%s:%s",
		obj.year,
		twoDigitNumber(obj.month),
		twoDigitNumber(obj.day),
		twoDigitNumber(h),
		twoDigitNumber(m),
		twoDigitNumber(s),
	)
}

// GetEnglishTime returns the same instant as a Gregorian [time.Time] in Asia/Kathmandu.
func (obj *NepaliTime) GetEnglishTime() time.Time {
	return *obj.englishTime
}

// Date returns the BS year, month (1–12) and day (1–32, depending on the month).
func (obj *NepaliTime) Date() (year, month, day int) {
	return obj.year, obj.month, obj.day
}

// Year returns the year in which nepalitime occurs.
func (obj *NepaliTime) Year() int {
	return obj.year
}

// Month returns the BS month, from 1 (Baisakh) through 12 (Chaitra).
func (obj *NepaliTime) Month() int {
	return obj.month
}

// Day returns the day of the month.
func (obj *NepaliTime) Day() int {
	return obj.day
}

// Weekday returns the day of the week.
// Sunday = 0,
// Monday = 1,
// Saturday = 6
func (obj *NepaliTime) Weekday() time.Weekday {
	return obj.englishTime.Weekday()
}

// Clock returns the hour, minute, and second of the day.
func (obj *NepaliTime) Clock() (hour, min, sec int) {
	return obj.englishTime.Clock()
}

// Hour returns the hour within the day, in the range [0, 23].
func (obj *NepaliTime) Hour() int {
	return obj.englishTime.Hour()
}

// Minute returns the minute offset within the hour, in the range [0, 59].
func (obj *NepaliTime) Minute() int {
	return obj.englishTime.Minute()
}

// Second returns the second offset within the minute, in the range [0, 59].
func (obj *NepaliTime) Second() int {
	return obj.englishTime.Second()
}

// Nanosecond returns the nanosecond offset within the second,
// in the range [0, 999999999].
func (obj *NepaliTime) Nanosecond() int {
	return obj.englishTime.Nanosecond()
}

// Format returns the BS date and local time using percent directives.
// For example, "%Y-%m-%d %H:%M:%S" produces the same output as [NepaliTime.String].
func (obj *NepaliTime) Format(format string) string {
	formatter := NewFormatter(obj)

	return formatter.Format(format)
}
