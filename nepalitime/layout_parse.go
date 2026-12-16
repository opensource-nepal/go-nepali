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
// Invalid dates, offsets and nonexistent local times return a [time.ParseError].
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
	hasClock                  bool
	offsetSeconds             int // east of UTC
	hasOffset, nepalZone      bool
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
	case "15", "03", "3", "04", "4", "05", "5", "pm", "PM":
		return p.clock(field, rest)
	case "MST":
		switch {
		case p.take("NPT"):
			p.nepalZone = true
			return true
		case p.take("UTC"), p.take("GMT"):
			return p.setOffset(0)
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

func (p *layoutParser) clock(field, rest string) bool {
	p.hasClock = true
	switch field {
	case "15":
		p.hour = p.number(2, false)
		return p.hour >= 0 && p.hour < 24
	case "03", "3":
		p.hour = p.number(2, field == "03")
		return p.hour >= 1 && p.hour <= 12
	case "04", "4":
		p.min = p.number(2, field == "04")
		return p.min >= 0 && p.min < 60
	case "pm", "PM":
		if (field == "PM" && p.take("AM")) || (field == "pm" && p.take("am")) {
			p.period = "am"
			return true
		}
		p.period = "pm"
		return p.take(field)
	}
	p.sec = p.number(2, field == "05")
	if p.sec < 0 || p.sec >= 60 {
		return false
	}
	// Go accepts a fraction immediately after seconds even when the
	// layout doesn't specify one.
	return isFraction(layoutField(rest)) || p.fraction(".999999999")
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
	for i < width && i < len(p.value) && isDigit(p.value[i]) {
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
	fixed := field[1] == '0'
	if !isFraction(p.value) || !isDigit(p.value[1]) {
		return !fixed
	}
	// Check every digit, even beyond the nine kept at nanosecond precision.
	digits := p.value[1:]
	n := 0
	for n < len(digits) && isDigit(digits[n]) && (!fixed || n < len(field)-1) {
		n++
	}
	if fixed && n != len(field)-1 {
		return false
	}
	p.hasClock = true
	p.nsec, _ = strconv.Atoi(digits[:min(n, 9)])
	for i := n; i < 9; i++ {
		p.nsec *= 10
	}
	p.value = digits[n:]
	return true
}

func (p *layoutParser) offset(field string) bool {
	if field[0] == 'Z' && p.take("Z") {
		return p.setOffset(0)
	}
	sign := 1
	if p.take("-") {
		sign = -1
	} else if !p.take("+") {
		return false
	}

	// Read hours, minutes and seconds directly. time.Parse normalizes +05:60
	// and can interpret an offset of -00:00:01 as no offset at all.
	seconds, unit := 0, 3600
	for i := 1; i < len(field); i += 2 {
		if field[i] == ':' {
			if !p.take(":") {
				return false
			}
			i++
		}
		part := p.number(2, true)
		if part < 0 || part >= 60 || (i == 1 && part >= 24) {
			return false
		}
		seconds += part * unit
		unit /= 60
	}
	return p.setOffset(sign * seconds)
}

func (p *layoutParser) setOffset(seconds int) bool {
	if p.hasOffset && p.offsetSeconds != seconds {
		return false
	}
	p.offsetSeconds, p.hasOffset = seconds, true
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
	if !p.hasOffset || p.nepalZone {
		nt, err := Date(p.year, month, day, p.hour, p.min, p.sec, p.nsec)
		if err != nil {
			return nil, err
		}
		// time.Date silently moves a clock in the 1986 gap forward by 15
		// minutes. A date alone is still valid on that day.
		if p.hasClock && (nt.Hour() != p.hour || nt.Minute() != p.min) {
			return nil, errors.New("local time does not exist in Nepal")
		}
		if _, offset := nt.englishTime.Zone(); p.hasOffset && offset != p.offsetSeconds {
			return nil, errors.New("offset does not match Nepal time")
		}
		return nt, nil
	}

	// Apply the offset to the corresponding Gregorian day. A zone change
	// can move the result into another BS month or year.
	date, err := dateConverter.NepaliToEnglish(p.year, month, day)
	if err != nil {
		return nil, err
	}
	wall := time.Date(date[0], time.Month(date[1]), date[2], p.hour, p.min, p.sec, p.nsec, time.UTC)
	return FromEnglishTime(wall.Add(-time.Duration(p.offsetSeconds) * time.Second))
}
