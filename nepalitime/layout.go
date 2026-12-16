package nepalitime

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opensource-nepal/go-nepali/dateConverter"
)

// Use the same abbreviations as node-nepali-datetime. The first three
// letters alone would make Ashadh and Ashwin indistinguishable.
var shortMonths = [...]string{
	"Bai", "Jes", "Asa", "Shr", "Bhd", "Asw", "Kar", "Man", "Pou", "Mag", "Fal", "Cha",
}

// Multi-character fields, longest match first. A single rune may itself
// be a field (e.g. 1 for month), or just literal text.
var layoutFields = map[byte][]string{
	'0': {"002", "01", "02", "03", "04", "05", "06"},
	'1': {"15"},
	'2': {"2006"},
	'_': {"__2", "_2"},
	'J': {"January", "Jan"},
	'M': {"Monday", "Mon", "MST"},
	'P': {"PM"},
	'p': {"pm"},
	'-': {"-07:00:00", "-070000", "-07:00", "-0700", "-07"},
	'Z': {"Z07:00:00", "Z070000", "Z07:00", "Z0700", "Z07"},
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// layoutField returns the leading Go reference-time field or one literal rune.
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
		if i == len(layout) || !isDigit(layout[i]) {
			return layout[:i]
		}
	}
	for _, field := range layoutFields[layout[0]] {
		if !strings.HasPrefix(layout, field) {
			continue
		}
		// Don't interpret the start of a word such as "Month" as "Mon".
		if (field == "Jan" || field == "Mon") && len(layout) > 3 && layout[3] >= 'a' && layout[3] <= 'z' {
			break
		}
		return field
	}
	_, size := utf8.DecodeRuneInString(layout)
	return layout[:size]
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
	var buf [64]byte
	result := buf[:0]
	nt := obj.nepaliTime
	for len(layout) > 0 {
		field := layoutField(layout)
		switch field {
		case "2006":
			result = append(result, obj.yearFull()...)
		case "06":
			result = append(result, obj.yearHalf()...)
		case "January":
			result = append(result, obj.monthName()...)
		case "Jan":
			result = append(result, shortMonths[nt.month-1]...)
		case "01":
			result = append(result, obj.monthNumber()...)
		case "1":
			result = append(result, obj.monthNumberNonzero()...)
		case "02":
			result = append(result, obj.day_()...)
		case "2":
			result = append(result, obj.dayNonzero()...)
		case "_2":
			result = fmt.Appendf(result, "%2d", nt.day)
		case "002":
			result = fmt.Appendf(result, "%03d", nt.yearDay())
		case "__2":
			result = fmt.Appendf(result, "%3d", nt.yearDay())
		default:
			// Weekday, clock, fractional seconds and zone describe the same
			// instant in either calendar.
			result = nt.englishTime.AppendFormat(result, field)
		}
		layout = layout[len(field):]
	}
	return string(result)
}
