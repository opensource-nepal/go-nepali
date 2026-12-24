package nepalitime_test

import (
	"fmt"
	"time"

	"github.com/opensource-nepal/go-nepali/nepalitime"
)

func ExampleDate() {
	// The last day of a BS month depends on both the month and the year.
	nt, err := nepalitime.Date(2081, 2, 32, 14, 29, 6, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(nt.Date())
	fmt.Println(nt.Clock())
	fmt.Println(nt.GetEnglishTime().Format(time.RFC3339))

	_, err = nepalitime.Date(2081, 1, 32, 0, 0, 0, 0)
	fmt.Println("32 Baisakh is valid:", err == nil)
	// Output:
	// 2081 2 32
	// 14 29 6
	// 2024-06-14T14:29:06+05:45
	// 32 Baisakh is valid: false
}

func ExampleFromEnglishTime() {
	// It is already midnight on the next day in Nepal.
	instant := time.Date(2024, time.April, 12, 18, 15, 0, 0, time.UTC)
	nt, err := nepalitime.FromEnglishTime(instant)
	if err != nil {
		panic(err)
	}
	fmt.Println(nt)
	fmt.Println(nt.Format("%A, %-d %B %Y"))
	fmt.Println(nt.GetEnglishTime().UTC().Equal(instant))
	// Output:
	// 2081-01-01 00:00:00
	// Saturday, 1 Baisakh 2081
	// true
}

func ExampleParse() {
	nt, err := nepalitime.Parse("2081/02/32 06:05 PM", "%Y/%m/%d %I:%M %p")
	if err != nil {
		panic(err)
	}
	fmt.Println(nt.Format("%Y-%m-%d %H:%M"))
	fmt.Println(nt.Weekday())
	// Output:
	// 2081-02-32 18:05
	// Friday
}

func ExampleNepaliTime_GetEnglishTime() {
	nt, err := nepalitime.Parse("2081-02-32", "%Y-%m-%d")
	if err != nil {
		panic(err)
	}
	// Add a calendar day in Nepal, then convert the result back to BS.
	next, err := nepalitime.FromEnglishTime(nt.GetEnglishTime().AddDate(0, 0, 1))
	if err != nil {
		panic(err)
	}
	fmt.Println(next)
	// Output:
	// 2081-03-01 00:00:00
}
