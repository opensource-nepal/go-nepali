package nepalitime_test

import (
	"testing"
	"time"

	"github.com/opensource-nepal/go-nepali/nepalitime"
)

func BenchmarkLayout(b *testing.B) {
	nt, err := nepalitime.Date(2081, 2, 32, 18, 5, 7, 123456789)
	if err != nil {
		b.Fatal(err)
	}

	for _, tc := range []struct{ name, layout string }{
		{"DateOnly", time.DateOnly},
		{"RFC3339Nano", time.RFC3339Nano},
		{"Named", "मिति: Monday 2 January 2006 at 3:04pm (MST)"},
	} {
		value := nt.FormatLayout(tc.layout)
		b.Run(tc.name+"/Parse", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := nepalitime.ParseLayout(tc.layout, value); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(tc.name+"/Format", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				nt.FormatLayout(tc.layout)
			}
		})
	}
}
