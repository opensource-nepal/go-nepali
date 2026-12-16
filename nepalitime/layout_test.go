package nepalitime_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/opensource-nepal/go-nepali/nepalitime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ExampleParseLayout() {
	nt, err := nepalitime.ParseLayout("Jan 2, 2006 at 3:04pm (MST)", "Jes 32, 2081 at 6:05pm (NPT)")
	if err != nil {
		panic(err)
	}
	fmt.Println(nt.FormatLayout(time.DateOnly))
	fmt.Println(nt.FormatLayout("Monday, 2 January 2006"))
	fmt.Println(nt.GetEnglishTime().Format(time.DateOnly))
	// Output:
	// 2081-02-32
	// Friday, 32 Jestha 2081
	// 2024-06-14
}

func TestFormatLayout(t *testing.T) {
	// 14 June 2024 was Friday, 32 Jestha 2081.
	nt, err := nepalitime.Date(2081, 2, 32, 18, 5, 7, 123400000)
	require.NoError(t, err)
	for _, tc := range []struct{ layout, want string }{
		{time.DateOnly, "2081-02-32"},
		{"2006-02-01", "2081-32-02"},
		{"Monday, 2 January 2006", "Friday, 32 Jestha 2081"},
		{time.ANSIC, "Fri Jes 32 18:05:07 2081"},
		{time.Kitchen, "6:05PM"},
		{time.RFC3339Nano, "2081-02-32T18:05:07.1234+05:45"},
		{"06/1/2 03:4:5,000 pm", "81/2/32 06:5:7,123 pm"},
		{"2006-002 (__2)", "2081-063 ( 63)"},
		{"मिति: 20060102_2006 (Month 1) %", "मिति: 20810232_2081 (Month 2) %"},
		{"", ""},
	} {
		assert.Equal(t, tc.want, nt.FormatLayout(tc.layout), tc.layout)
	}
}

func TestParseLayout(t *testing.T) {
	for _, tc := range []struct{ layout, value, want string }{
		{"Jan 2, 2006 at 3:04pm (MST)", "Jes 32, 2081 at 6:05pm (NPT)", "2081-02-32 18:05:00"},
		{"Monday, 2 January 2006", "Friday, 32 jEsThA 2081", "2081-02-32 00:00:00"},
		{"2/1/06 3:04PM", "1/1/81 12:00AM", "2081-01-01 00:00:00"},
		{"20060102150405", "20810232180507", "2081-02-32 18:05:07"},
		{time.ANSIC, "Sat Bai  1 12:00:00 2081", "2081-01-01 12:00:00"},
		{"2006 3:04 pm", "2081 12:00 pm", "2081-01-01 12:00:00"},
		{"06 3:4:5pm", "00 1:2:3am", "2000-01-01 01:02:03"},
		{"2006-002", "2081-366", "2081-12-31 00:00:00"},
		{"__2/06", " 63/81", "2081-02-32 00:00:00"},
		{"मिति: 2006.01.02", "मिति: 2081.02.32", "2081-02-32 00:00:00"},
		{time.RFC3339, "2081-02-32T18:15:00Z", "2081-03-01 00:00:00"},
		{time.RFC3339, "2081-01-01T00:01:00+06:00", "2080-12-30 23:46:00"},
		{"2006-01-02 15:04 MST", "2081-12-31 23:00 UTC", "2082-01-01 04:45:00"},
		{time.RFC3339, "2000-01-01T00:00:00+05:30", "2000-01-01 00:00:00"},
		{time.RFC3339, "2000-01-01T23:00:00Z", "2000-01-02 04:30:00"},
		{time.RFC3339, "2099-12-29T23:00:00Z", "2099-12-30 04:45:00"},
		{"2006-01-02 15:04:05 -07:00:00", "2081-02-32 18:14:59 -00:00:01", "2081-03-01 00:00:00"},
		{"2006 15:04:05 Z070000", "2081 00:00:00 +054501", "2080-12-30 23:59:59"},
		{"2006 15:04 Z07", "2081 10:00 +05", "2081-01-01 10:45:00"},
		{"2006 15:04 -0700 MST", "2081 10:30 +0545 NPT", "2081-01-01 10:30:00"},
		{"2006 15:04 MST -0700", "2000 10:30 NPT +0530", "2000-01-01 10:30:00"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			got, err := nepalitime.ParseLayout(tc.layout, tc.value)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.String())
			assert.Equal(t, "Asia/Kathmandu", got.GetEnglishTime().Location().String())
		})
	}
}

func TestParseLayoutFraction(t *testing.T) {
	for _, tc := range []struct {
		layout, value string
		nanoseconds   int
	}{
		{"", ".0123456789", 12345678}, // implicit, truncated to nanoseconds
		{".000", ",012", 12000000},
		{".999", ".1", 100000000},
		{".999", "", 0},
	} {
		nt, err := nepalitime.ParseLayout(time.DateTime+tc.layout, "2081-02-32 18:05:07"+tc.value)
		require.NoError(t, err, tc.value)
		assert.Equal(t, tc.nanoseconds, nt.Nanosecond(), tc.value)
	}
}

func TestLayoutYearDayAfterOffsetChange(t *testing.T) {
	// Nepal advanced its clocks by 15 minutes on 1 January 1986. The next
	// midnight still starts BS day 265, even though fewer than 264*24 hours elapsed.
	nt, err := nepalitime.Date(2042, 9, 18, 0, 0, 0, 0)
	require.NoError(t, err)
	assert.Equal(t, "2042-265", nt.FormatLayout("2006-002"))
}

func TestParseLayoutKathmanduClockChange(t *testing.T) {
	// 1 January 1986 began at 00:15 in Kathmandu. A date without a clock
	// is valid, but an explicit 00:14:59 never occurred in Nepal.
	day, err := nepalitime.ParseLayout(time.DateOnly, "2042-09-17")
	require.NoError(t, err)
	assert.Equal(t, "2042-09-17 00:15:00", day.String())

	_, err = nepalitime.ParseLayout(time.DateTime, "2042-09-17 00:14:59")
	require.Error(t, err)
	_, err = nepalitime.ParseLayout("2006-01-02 15:04 MST", "2042-09-17 00:00 NPT")
	require.Error(t, err)

	instant, err := nepalitime.ParseLayout(time.RFC3339, "2042-09-17T00:00:00+05:30")
	require.NoError(t, err)
	assert.True(t, instant.GetEnglishTime().Equal(day.GetEnglishTime()))
}

func TestLayoutRoundTrip(t *testing.T) {
	for month := 1; month <= 12; month++ {
		nt, err := nepalitime.Date(2081, month, 3, 0, 4, 5, 123456789)
		require.NoError(t, err)
		for _, layout := range []string{
			time.RFC3339Nano, "Mon Jan _2 03:04:05.000000000 PM MST 2006",
			"January 2, 2006 15:04:05,999999999 -0700", "2006-002 15:04:05.999999999",
		} {
			value := nt.FormatLayout(layout)
			got, err := nepalitime.ParseLayout(layout, value)
			require.NoError(t, err, value)
			assert.True(t, nt.GetEnglishTime().Equal(got.GetEnglishTime()), value)
		}
	}
}

func TestParseLayoutRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct{ layout, value string }{
		{time.DateOnly, "2081-03-32"},
		{time.DateOnly, "2081-02-00"},
		{time.DateOnly, "2081-00-01"},
		{time.DateOnly, "2081-13-01"},
		{time.DateOnly, "1999-12-31"},
		{time.DateOnly, "2100-01-01"},
		{time.DateOnly, "not a date"},
		{time.DateOnly, "2081-2-01"},
		{time.DateOnly, "2081-02-32!"},
		{time.DateOnly, "2081-02-"},
		{time.TimeOnly, "00:00:00"},
		{"2006-002", "2080-366"},
		{"2006-002", "2081-000"},
		{"2006-002", "1999-001"},
		{"2006-01-02 002", "2081-02-32 064"},
		{"2 January 2006", "32 February 2081"},
		{"Mon 2006", "Foo 2081"},
		{"2006 03PM", "2081 13PM"},
		{"2006 3pm", "2081 6PM"},
		{time.DateTime, "2081-02-32 24:00:00"},
		{time.DateTime, "2081-02-32 12:60:00"},
		{time.DateTime, "2081-02-32 12:00:60"},
		{"2006 15:04:05.000", "2081 12:34:56.1"},
		{"2006 15:04:05.000", "2081 12:34:56.12x"},
		{"2006 05.0000000000", "2081 05.123456789X"},
		{time.RFC3339, "2081-02-32T12:00:00+25:00"},
		{time.RFC3339, "2081-02-32T12:00:00+24:01"},
		{time.RFC3339, "2081-02-32T12:00:00+05:60"},
		{time.RFC3339, "2081-02-32T12:00:00+05-45"},
		{"2006 -070000", "2081 +054560"},
		{"2006 MST -0700", "2081 UTC +0545"},
		{"2006 -0700 MST", "2081 +0545 UTC"},
		{"2006 MST -0700", "2081 NPT +0530"},
		{time.RFC3339, "2081-03-32T12:00:00Z"},
		{time.RFC3339, "2000-01-01T00:00:00+06:00"},
		{time.RFC3339, "2099-12-30T23:00:00Z"},
		{"2006 MST", "2081 XYZ"},
	} {
		got, err := nepalitime.ParseLayout(tc.layout, tc.value)
		var parseErr *time.ParseError
		assert.ErrorAs(t, err, &parseErr, tc.value)
		assert.Nil(t, got, tc.value)
	}
}
