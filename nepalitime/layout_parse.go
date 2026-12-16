package nepalitime

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/opensource-nepal/go-nepali/constants"
	"github.com/opensource-nepal/go-nepali/dateConverter"
)

// ParseLayout parses a Bikram Sambat date using a Go reference-time layout.
// As in [time.Parse], the layout comes first. A year is required; 06 means
// 2000–2099 BS. Missing month and day default to 1. Times without an explicit
// offset are in Asia/Kathmandu. MST accepts NPT, UTC, GMT or a numeric ±hhmm.
func ParseLayout(layout, value string) (*NepaliTime, error) {
	p := layoutParser{value: value}
	for rest := layout; rest != ""; {
		field := layoutField(rest)
		rest = rest[len(field):]
		start := p.value
		if !p.consume(field, rest) {
			return nil, &time.ParseError{Layout: layout, Value: value, LayoutElem: field, ValueElem: start}
		}
		if field == " " {
			rest = strings.TrimLeft(rest, " ")
			p.value = strings.TrimLeft(p.value, " ")
		}
	}
	if p.value != "" {
		return nil, &time.ParseError{
			Layout: layout, Value: value, ValueElem: p.value,
			Message: ": extra text: " + strconv.Quote(p.value),
		}
	}
	nt, err := p.nepaliTime()
	if err != nil {
		return nil, &time.ParseError{Layout: layout, Value: value, Message: ": " + err.Error()}
	}
	return nt, nil
}

type layoutParser struct {
	value                     string
	year, month, day, yearDay int
	hour, min, sec, nsec      int
	period                    string
	zone                      *time.Location
}

func (p *layoutParser) consume(field, rest string) bool {
	switch field {
	case "2006", "06":
		p.year = p.number(len(field), true)
		if p.year < 0 {
			return false
		}
		if field == "06" {
			p.year += 2000
		}
		return true
	case "January", "Jan":
		names := constants.NepaliMonths[:]
		if field == "Jan" {
			names = shortMonths[:]
		}
		for i, name := range names {
			if p.name(name) {
				p.month = i + 1
				return true
			}
		}
		return false
	case "01", "1":
		p.month = p.number(2, field == "01")
		return p.month > 0 && p.month <= 12
	case "02", "2", "_2":
		if field == "_2" {
			p.value = strings.TrimPrefix(p.value, " ")
		}
		p.day = p.number(2, field == "02")
		return p.day > 0
	case "002", "__2":
		if field == "__2" {
			p.value = strings.TrimPrefix(strings.TrimPrefix(p.value, " "), " ")
		}
		p.yearDay = p.number(3, field == "002")
		return p.yearDay > 0
	case "Monday", "Mon":
		// Like time.Parse, check the spelling but don't use it to set the date.
		for d := time.Sunday; d <= time.Saturday; d++ {
			name := d.String()
			if field == "Mon" {
				name = name[:3]
			}
			if p.name(name) {
				return true
			}
		}
		return false
	case "15":
		p.hour = p.number(2, false)
		return p.hour >= 0 && p.hour < 24
	case "03", "3":
		p.hour = p.number(2, field == "03")
		return p.hour >= 1 && p.hour <= 12
	case "04", "4":
		p.min = p.number(2, field == "04")
		return p.min >= 0 && p.min < 60
	case "05", "5":
		p.sec = p.number(2, field == "05")
		if p.sec < 0 || p.sec >= 60 {
			return false
		}
		// Go also accepts a fraction directly after seconds when omitted
		// from the layout.
		if !isFraction(layoutField(rest)) {
			return p.fraction(".999999999")
		}
		return true
	case "pm", "PM":
		if (field == "PM" && p.take("AM")) || (field == "pm" && p.take("am")) {
			p.period = "am"
			return true
		}
		p.period = "pm"
		return p.take(field)
	case "MST":
		switch {
		case p.take("NPT"):
			return true
		case p.take("UTC"), p.take("GMT"):
			p.zone = time.UTC
			return true
		default:
			// The Kathmandu zone name in tzdata is numeric (+0545 or +0530).
			return p.offset("-0700")
		}
	}
	if isFraction(field) {
		return p.fraction(field)
	}
	if len(field) > 1 && (field[0] == 'Z' || field[0] == '-') {
		return p.offset(field)
	}
	return p.take(field)
}

func (p *layoutParser) take(literal string) bool {
	var ok bool
	p.value, ok = strings.CutPrefix(p.value, literal)
	return ok
}

func (p *layoutParser) name(name string) bool {
	if len(p.value) < len(name) || !strings.EqualFold(p.value[:len(name)], name) {
		return false
	}
	p.value = p.value[len(name):]
	return true
}

// number reads up to width digits, returning -1 on a missing or short field.
func (p *layoutParser) number(width int, fixed bool) int {
	i := 0
	for i < width && i < len(p.value) && p.value[i] >= '0' && p.value[i] <= '9' {
		i++
	}
	if i == 0 || (fixed && i < width) {
		return -1
	}
	n, _ := strconv.Atoi(p.value[:i])
	p.value = p.value[i:]
	return n
}

func isFraction(field string) bool {
	return len(field) > 1 && (field[0] == '.' || field[0] == ',')
}

func (p *layoutParser) fraction(field string) bool {
	n := len(field)
	if field[1] == '9' {
		if len(p.value) < 2 || (p.value[0] != '.' && p.value[0] != ',') || p.value[1] < '0' || p.value[1] > '9' {
			return true
		}
		n = 2
		for n < len(p.value) && p.value[n] >= '0' && p.value[n] <= '9' {
			n++
		}
	}
	if len(p.value) < n {
		return false
	}
	t, err := time.Parse(field, p.value[:n])
	if err != nil {
		return false
	}
	p.nsec = t.Nanosecond()
	p.value = p.value[n:]
	return true
}

func (p *layoutParser) offset(field string) bool {
	n := len(field)
	if field[0] == 'Z' && strings.HasPrefix(p.value, "Z") {
		n = 1
	}
	if len(p.value) < n {
		return false
	}
	t, err := time.ParseInLocation(field, p.value[:n], time.UTC)
	if err != nil {
		return false
	}
	p.zone = t.Location()
	p.value = p.value[n:]
	return true
}

func (p *layoutParser) resolveYearDay() error {
	start, err := yearStart(p.year)
	if err != nil {
		return err
	}
	y, m, d := start.AddDate(0, 0, p.yearDay-1).Date()
	date, err := dateConverter.EnglishToNepali(y, int(m), d)
	if err != nil || date[0] != p.year {
		return errors.New("day of year out of range")
	}
	if (p.month != 0 && p.month != date[1]) || (p.day != 0 && p.day != date[2]) {
		return errors.New("day of year does not match month and day")
	}
	p.month, p.day = date[1], date[2]
	return nil
}

func (p *layoutParser) nepaliTime() (*NepaliTime, error) {
	if p.year == 0 {
		return nil, errors.New("unable to parse year")
	}
	if p.yearDay != 0 {
		if err := p.resolveYearDay(); err != nil {
			return nil, err
		}
	}
	if p.period == "pm" && p.hour < 12 {
		p.hour += 12
	} else if p.period == "am" && p.hour == 12 {
		p.hour = 0
	}
	month, day := max(1, p.month), max(1, p.day)
	if p.zone == nil {
		return Date(p.year, month, day, p.hour, p.min, p.sec, p.nsec)
	}

	// Apply the offset to the corresponding Gregorian day. A zone change
	// can move the result into another BS month or year.
	date, err := dateConverter.NepaliToEnglish(p.year, month, day)
	if err != nil {
		return nil, err
	}
	return FromEnglishTime(time.Date(date[0], time.Month(date[1]), date[2], p.hour, p.min, p.sec, p.nsec, p.zone))
}
