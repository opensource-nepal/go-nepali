package nepalitime

import (
	"fmt"
	"strings"
	"time"

	"github.com/opensource-nepal/go-nepali/dateConverter"
)

// Use the same abbreviations as node-nepali-datetime. The first three
// letters alone would make Ashadh and Ashwin indistinguishable.
var shortMonths = [...]string{
	"Bai", "Jes", "Asa", "Shr", "Bhd", "Asw", "Kar", "Man", "Pou", "Mag", "Fal", "Cha",
}

// Longer fields precede their prefixes, e.g. 15 (hour) before 1 (month).
var layoutFields = [...]string{
	"2006", "06", "January", "Jan", "01", "15", "1", "002", "__2", "_2", "02", "2",
	"Monday", "Mon", "03", "3", "04", "4", "05", "5", "PM", "pm", "MST",
	"-07:00:00", "-070000", "-07:00", "-0700", "-07",
	"Z07:00:00", "Z070000", "Z07:00", "Z0700", "Z07",
}

// layoutField returns the leading Go reference-time field or one literal byte.
func layoutField(layout string) string {
	if layout == "" {
		return ""
	}
	if strings.HasPrefix(layout, "_2006") {
		return "_" // literal underscore followed by a year
	}
	if len(layout) > 1 && (layout[0] == '.' || layout[0] == ',') && (layout[1] == '0' || layout[1] == '9') {
		i := 2
		for i < len(layout) && layout[i] == layout[1] {
			i++
		}
		if i == len(layout) || layout[i] < '0' || layout[i] > '9' {
			return layout[:i]
		}
	}
	for _, field := range layoutFields {
		if !strings.HasPrefix(layout, field) {
			continue
		}
		// Don't interpret the start of a word such as "Month" as "Mon".
		if (field == "Jan" || field == "Mon") && len(layout) > 3 && layout[3] >= 'a' && layout[3] <= 'z' {
			break
		}
		return field
	}
	return layout[:1]
}

// Count calendar days at UTC midnight so Nepal's 1986 offset change cannot
// turn a whole day into 23 hours and 45 minutes.
func yearStart(year int) (time.Time, error) {
	date, err := dateConverter.NepaliToEnglish(year, 1, 1)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(date[0], time.Month(date[1]), date[2], 0, 0, 0, 0, time.UTC), nil
}

func (obj *NepaliTime) yearDay() int {
	start, _ := yearStart(obj.year)
	y, m, d := obj.englishTime.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return 1 + int(today.Sub(start)/(24*time.Hour))
}

// FormatLayout formats the Bikram Sambat date and Nepal time using Go's
// reference time (see [time.Layout]). January and Jan denote Nepali months.
func (obj *NepaliTime) FormatLayout(layout string) string {
	return NewFormatter(obj).FormatLayout(layout)
}

// FormatLayout is the formatter equivalent of [NepaliTime.FormatLayout].
func (obj *NepaliFormatter) FormatLayout(layout string) string {
	var result strings.Builder
	result.Grow(len(layout))
	nt := obj.nepaliTime
	for len(layout) > 0 {
		field := layoutField(layout)
		switch field {
		case "2006":
			result.WriteString(obj.yearFull())
		case "06":
			result.WriteString(obj.yearHalf())
		case "January":
			result.WriteString(obj.monthName())
		case "Jan":
			result.WriteString(shortMonths[nt.month-1])
		case "01":
			result.WriteString(obj.monthNumber())
		case "1":
			result.WriteString(obj.monthNumberNonzero())
		case "02":
			result.WriteString(obj.day_())
		case "2":
			result.WriteString(obj.dayNonzero())
		case "_2":
			fmt.Fprintf(&result, "%2d", nt.day)
		case "002":
			fmt.Fprintf(&result, "%03d", nt.yearDay())
		case "__2":
			fmt.Fprintf(&result, "%3d", nt.yearDay())
		default:
			// Weekday, clock, fractional seconds and zone describe the same
			// instant in either calendar.
			result.WriteString(nt.englishTime.Format(field))
		}
		layout = layout[len(field):]
	}
	return result.String()
}
