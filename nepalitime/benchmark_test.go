package nepalitime_test

import (
	"testing"

	"github.com/opensource-nepal/go-nepali/nepalitime"
)

// Keep the existing API benchmarks independent of the Go layout methods so
// they can also be run on releases that predate ParseLayout and FormatLayout.
func BenchmarkNepaliTime(b *testing.B) {
	nt, err := nepalitime.Date(2081, 2, 32, 0, 0, 0, 0)
	if err != nil {
		b.Fatal(err)
	}
	english := nt.GetEnglishTime()
	b.Run("Date", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := nepalitime.Date(2081, 2, 32, 0, 0, 0, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("FromEnglishTime", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := nepalitime.FromEnglishTime(english); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Parse", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := nepalitime.Parse("2081-02-32", "%Y-%m-%d"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Format", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			nt.Format("%Y-%m-%d")
		}
	})
}
