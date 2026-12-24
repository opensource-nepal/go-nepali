## Nepali

[![CI status](https://github.com/opensource-nepal/go-nepali/actions/workflows/nepali-ci.yml/badge.svg?branch=main)](https://github.com/opensource-nepal/go-nepali/actions)
[![codecov](https://codecov.io/gh/opensource-nepal/go-nepali/branch/main/graph/badge.svg?token=PTUHYWCJ4I)](https://codecov.io/gh/opensource-nepal/go-nepali)
[![Release](https://img.shields.io/github/v/release/opensource-nepal/go-nepali?label=Latest)](https://github.com/opensource-nepal/go-nepali/releases)
[![License](https://img.shields.io/github/license/opensource-nepal/go-nepali?label=License)](https://github.com/opensource-nepal/go-nepali/blob/main/LICENSE)

Convert between Bikram Sambat (BS) and Gregorian dates in Go. This project
is based on [py-nepali](https://github.com/opensource-nepal/py-nepali).

- Use [nepalitime](https://pkg.go.dev/github.com/opensource-nepal/go-nepali/nepalitime)
  for dates and times in `Asia/Kathmandu`, including parsing and formatting.
- Use [dateConverter](https://pkg.go.dev/github.com/opensource-nepal/go-nepali/dateConverter)
  when you only need a year, month and day. Both packages count months from 1.

### Installing

From a directory with a `go.mod` file, add the package you need:

```shell
go get github.com/opensource-nepal/go-nepali/nepalitime
go get github.com/opensource-nepal/go-nepali/dateConverter
```

### Quick start

The same instant can fall on different dates in UTC and Nepal. Save this as
`main.go` and run `go run .` to see the start of the BS year 2081:

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/opensource-nepal/go-nepali/nepalitime"
)

func main() {
    instant := time.Date(2024, time.April, 12, 18, 15, 0, 0, time.UTC)
    nt, err := nepalitime.FromEnglishTime(instant)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(nt)                                      // 2081-01-01 00:00:00
    fmt.Println(nt.Format("%A, %-d %B %Y"))              // Saturday, 1 Baisakh 2081
    fmt.Println(nt.GetEnglishTime().Format(time.RFC3339)) // 2024-04-13T00:00:00+05:45
}
```

`FromEnglishTime` converts the instant to Nepal time before looking up the
BS date. Use `GetEnglishTime().UTC()` to recover the UTC timestamp. In a
minimal container without a time zone database, include `import _ "time/tzdata"`
in your application.

### Usage

See the [runnable examples](nepalitime/example_test.go) for day 32, invalid
dates, parsing and date arithmetic. Run them with `go test ./nepalitime -run Example`
from the root of this repository.

1. `nepalitime`

   1. Create a BS date with `Date(year, month, day, hour, minute, second, nanosecond)`.
      Check the error before using the result. For example, Jestha has 32 days
      in 2081, but Baisakh has only 31.

      ```go
      nt, err := nepalitime.Date(2081, 2, 32, 14, 29, 6, 0)
      if err != nil {
          log.Fatal(err)
      }
      fmt.Println(nt.Date())  // 2081 2 32
      fmt.Println(nt.Clock()) // 14 29 6
      ```

      Individual fields are also available through `Year`, `Month`, `Day`,
      `Weekday`, `Hour`, `Minute`, `Second` and `Nanosecond`.

   2. Use `GetNepaliLocation()` when the input is a Gregorian date and a local
      Nepal clock reading. For an existing `time.Time` in any zone, pass it
      directly to `FromEnglishTime`.

      ```go
      local := time.Date(2024, time.June, 14, 14, 29, 6, 0, nepalitime.GetNepaliLocation())
      nt, err := nepalitime.FromEnglishTime(local)
      ```

   3. To parse a date string into a `NepaliTime` object the `Parse` function can be used. This is the Nepali equivalent of the `time.Parse` function of go but instead of using the time parsing format of `Mon Jan 2 15:04:05 -0700 MST 2006` we decided to go with the `%Y/%m/%d` style parsing. We intend on supporting the go style formatting in the upcoming releases. Please see [directives](#date-directives) section to know which directives we support.

      ```go
      nt, err := nepalitime.Parse("2081/02/32 06:05 PM", "%Y/%m/%d %I:%M %p")
      if err != nil {
          log.Fatal(err)
      }
      fmt.Println(nt.Format("%Y-%m-%d %H:%M")) // 2081-02-32 18:05
      ```

      `Parse` requires a year. `%y` maps `00`–`99` to 2000–2099 BS. Omitted
      month and day default to 1, and omitted clock fields default to zero.

   4. `nepalitime.Now()` returns the current BS date and time in Nepal.
      `nepalitime.GetCurrentEnglishTime()` returns the current Gregorian
      `time.Time` in the same location.

   5. Use `Format` to display a BS date with [percent directives](#date-directives).
      Use `GetEnglishTime().Format(time.RFC3339)` for a Gregorian timestamp.
      ```go
      
      import (
        "fmt"
        "github.com/opensource-nepal/go-nepali/nepalitime"
      )
      
      npTime, _ := nepalitime.Date(2079, 10, 15, 14, 29, 6, 123)
      fmt.Println(npTime.Format("%Y/%m/%d %H:%M:%S:%f"))
      ```
      _Please see [directives](#date-directives) section to know which directives we support._

2. The `dateConverter` functions return a pointer to a `[3]int` containing
   the year, month and day. Check the error before using the result.

   ```go
   bs, err := dateConverter.EnglishToNepali(2024, 6, 14)
   if err != nil {
       log.Fatal(err)
   }
   fmt.Println(*bs) // [2081 2 32]
   ad, err := dateConverter.NepaliToEnglish(bs[0], bs[1], bs[2])
   if err != nil {
       log.Fatal(err)
   }
   fmt.Println(*ad) // [2024 6 14]
   ```

#### Date Directives

| Directive | Meaning                                                  | Example                                  |
|-----------|----------------------------------------------------------|------------------------------------------|
| `%d`      | Day of the month as a zero-padded decimal number.        | 01, 02, …, 32                            |
| `%-d`     | Day of the month as a decimal number.                    | 1, 2, …, 32                              |
| `%m`      | Month as a zero-padded decimal number.                   | 01, 02, …, 12                            |
| `%-m`     | Month as a decimal number.                               | 1, 2, …, 12                              |
| `%B`      | Month as a string                                        | Baisakh, Jestha, ..., Chaitra            |
| `%A`      | Full name of day of the week                             | Sunday, Monday, ..., Saturday            |
| `%a`      | Abbreviated weekday name (formatting only).              | Sun, Mon, ..., Sat                       |
| `%y`      | Year without century as a zero-padded decimal number.    | 00, 01, …, 99                            |
| `%Y`      | Four-digit BS year.                                      | 2000, 2001, …, 2099                      |
| `%H`      | Hour (24-hour clock) as a zero-padded decimal number.    | 00, 01, …, 23                            |
| `%-H`     | Hour (24-hour clock) as a decimal number.                | 0, 1, …, 23                              |
| `%I`      | Hour (12-hour clock) as a zero-padded decimal number.    | 01, 02, …, 12                            |
| `%-I`     | Hour (12-hour clock) as a decimal number.                | 1, 2, …, 12                              |
| `%p`      | AM or PM, used with the 12-hour clock.                  | AM, PM                                  |
| `%M`      | Minute as a zero-padded decimal number.                  | 00, 01, …, 59                            |
| `%-M`     | Minute as a decimal number.                              | 0, 1, …, 59                              |
| `%S`      | Second as a zero-padded decimal number.                  | 00, 01, …, 59                            |
| `%-S`     | Second as a decimal number.                              | 0, 1, …, 59                              |
| `%f`      | Nanoseconds, printed with at least six digits.           | 000000, 000123, 123456789                |
| `%-f`     | Unpadded nanoseconds (formatting only).                  | 0, 123, 123456789                        |
| `%%`      | A literal `'%'` character.                               | %                                        |

## Contribution

We appreciate feedback and contribution to this package. To get started please see our [contribution guide](contributing.md)
