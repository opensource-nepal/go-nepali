package nepalitime_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/opensource-nepal/go-nepali/nepalitime"
	"github.com/stretchr/testify/assert"
)

// TODO: currently we only provide a read-only
// value of NepaliTime struct so, to test only
// the String() method is to be tested
// these tests might require changes once manipulation
// of the NepaliTime struct is provided

func TestParseWithYmdSlashFormat(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "2079/10/14"
	format := "%Y/%m/%d"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParseConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := nepalitime.Parse("2081-02-32", "%Y-%m-%d")
			if assert.NoError(t, err) {
				assert.Equal(t, "2081-02-32 00:00:00", got.String())
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestParseIncompleteDirective(t *testing.T) {
	for _, format := range []string{"%", "%-", "%Y%", "%Y%-"} {
		got, err := nepalitime.Parse("2081", format)
		assert.Error(t, err, "format %q", format)
		assert.Nil(t, got)
	}
}

func TestParseLiteralBackslash(t *testing.T) {
	got, err := nepalitime.Parse(`2081\02\32`, `%Y\%m\%d`)
	if assert.NoError(t, err) {
		assert.Equal(t, "2081-02-32 00:00:00", got.String())
	}
}

func TestParserWithymdSlashFormat(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "79/10/14"
	format := "%y/%m/%d"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithdmYSlashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "14/10/2079"
	format := "%d/%m/%Y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithdmySlashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "14/10/79"
	format := "%d/%m/%y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithdBYSlashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "14/Magh/2079"
	format := "%d/%B/%Y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParseNamedDates(t *testing.T) {
	for _, tc := range []struct {
		value, format, want string
	}{
		{"01 Chaitra 2081", "%d %B %Y", "2081-12-01 00:00:00"},
		{"2081-02-32 Friday", "%Y-%m-%d %A", "2081-02-32 00:00:00"},
		{"Friday, 32 JESTHA 2081", "%A, %d %B %Y", "2081-02-32 00:00:00"},
		{"32 Jestha 2081, Friday", "%d %B %Y, %A", "2081-02-32 00:00:00"},
	} {
		got, err := nepalitime.Parse(tc.value, tc.format)
		if assert.NoError(t, err, tc.value) {
			assert.Equal(t, tc.want, got.String(), tc.value)
		}
	}

	_, err := nepalitime.Parse("2081-02-32 Funday", "%Y-%m-%d %A")
	assert.Error(t, err)
}

func TestNamedDateRoundTrip(t *testing.T) {
	const format = "मिति: %d %B %Y, %A %I:%M %p"
	for month := 1; month <= 12; month++ {
		date, err := nepalitime.Date(2081, month, 1, 12, 30, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		text := date.Format(format)
		got, err := nepalitime.Parse(text, format)
		if assert.NoError(t, err, text) {
			assert.Equal(t, date.String(), got.String(), text)
		}
	}
}

func TestParserWithmdYSlashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "10/14/2079"
	format := "%m/%d/%Y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithmdySlashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "10/14/79"
	format := "%m/%d/%y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParseWithYmdDashFormat(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "2079-10-14"
	format := "%Y-%m-%d"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithymdDashFormat(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "79-10-14"
	format := "%y-%m-%d"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithdmYDashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "14-10-2079"
	format := "%d-%m-%Y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithdmyDashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "14-10-79"
	format := "%d-%m-%y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithmdYDashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "10-14-2079"
	format := "%m-%d-%Y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithmdyDashForm(t *testing.T) {
	// 2079 magh 14
	datetimeStr := "10-14-79"
	format := "%m-%d-%y"

	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithYmdHMSForm(t *testing.T) {
	// 2079 magh 14 21:27:30
	datetimeStr := "2079/10/14 21:27:30"
	format := "%Y/%m/%d %H:%M:%S"

	expected := "2079-10-14 21:27:30"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithYmdIMSForm(t *testing.T) {
	// 2079 magh 14 21:27:30
	datetimeStr := "2079/10/14 09:27:30 PM"
	format := "%Y/%m/%d %I:%M:%S %p"

	expected := "2079-10-14 21:27:30"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithYmdIMSWithoutAmPm(t *testing.T) {
	datetimeStr := "2079/10/14 09:27:30"
	format := "%Y/%m/%d %I:%M:%S"

	expected := "2079-10-14 09:27:30"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParserWithYmdHMSf(t *testing.T) {
	datetimeStr := "2079/10/14 09:27:30:1"
	format := "%Y/%m/%d %H:%M:%S:%f"

	expected := "2079-10-14 09:27:30"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Equal(t, got.Nanosecond(), 100000)
	assert.Nil(t, err, "error should be nil")
}

func TestParseWithSpecialCharacters(t *testing.T) {
	// 2079 magh 14 21:27:30
	datetimeStr := "2079/10/14 21:27:30 $*#()%"
	format := "%Y/%m/%d %H:%M:%S $*#()%%"

	expected := "2079-10-14 21:27:30"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParseWithSpecialCharactersBetweenYearAndMonth(t *testing.T) {
	// 2079 magh 14 21:27:30
	datetimeStr := "2079/$*#()%10/14"
	format := "%Y/$*#()%%%m/%d"
	expected := "2079-10-14 00:00:00"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Equal(t, expected, got.String(), fmt.Sprintf("expected: %s - got: %s", expected, got))
	assert.Nil(t, err, "error should be nil")
}

func TestParseWithErrorNousFormats(t *testing.T) {
	datetimeStr := "2079/10/14"
	format := "%y-%m-%d"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Nil(t, got, "NepaliTime object should be nil")
	assert.EqualError(t, err, "datetime string did not match with given format", "error message did not match")
}

func TestParseWithRandomFormats(t *testing.T) {
	datetimeStr := "2079/10/14"
	format := "%k"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Nil(t, got, "NepaliTime object should be nil")
	assert.EqualError(t, err, "the format '%k' isn't supported", "error message did not match")
}

func TestParseForInvalidYear(t *testing.T) {
	datetimeStr := "0000"
	format := "%Y"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Nil(t, got, "NepaliTime object should be nil")
	assert.EqualError(t, err, "date is out of range", "error message did not match")
}

func TestParseForValidYear(t *testing.T) {
	datetimeStr := "2079"
	format := "%Y"
	got, err := nepalitime.Parse(datetimeStr, format)
	assert.Nil(t, err, "error should be nil")
	assert.Equal(t, got.String(), "2079-01-01 00:00:00")
}

func TestParseWithoutYear(t *testing.T) {
	datetimeStr := "01-02"
	format := "%m-%d"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Nil(t, got, "NepaliTime object should be nil")
	assert.NotNil(t, err)
}

func TestParseWithHyphenFormat(t *testing.T) {
	datetimeStr := "2079-1-2"
	format := "%Y-%-m-%-d"
	got, err := nepalitime.Parse(datetimeStr, format)
	assert.Nil(t, err, "error should be nil")
	assert.Equal(t, got.String(), "2079-01-02 00:00:00")
}

func TestParseWithValidRegexFormat(t *testing.T) {
	datetimeStr := "2079"
	format := `(?P<Y>\d\d\d\d)`
	got, err := nepalitime.Parse(datetimeStr, format)
	assert.Nil(t, got, "NepaliTime object should be nil")
	assert.EqualError(t, err, "datetime string did not match with given format", "error message did not match")
}

func TestParseFor12AM(t *testing.T) {
	datetimeStr := "2079/10/14 12:00:00 AM"
	format := "%Y/%m/%d %I:%M:%S %p"

	got, err := nepalitime.Parse(datetimeStr, format)

	assert.Nil(t, err, "error should be nil")
	assert.Equal(t, got.String(), "2079-10-14 00:00:00")
}
