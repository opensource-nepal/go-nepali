## Nepali

[![CI status](https://github.com/opensource-nepal/go-nepali/actions/workflows/nepali-ci.yml/badge.svg?branch=main)](https://github.com/opensource-nepal/go-nepali/actions)
[![codecov](https://codecov.io/gh/opensource-nepal/go-nepali/branch/main/graph/badge.svg?token=PTUHYWCJ4I)](https://codecov.io/gh/opensource-nepal/go-nepali)
[![Release](https://img.shields.io/github/v/release/opensource-nepal/go-nepali?label=Latest)](https://github.com/opensource-nepal/go-nepali/releases)
[![License](https://img.shields.io/github/license/opensource-nepal/go-nepali?label=License)](https://github.com/opensource-nepal/go-nepali/blob/main/LICENSE)


This is a `golang` implementation of the package from [opensource-nepal](https://github.com/opensource-nepal)'s `python` package [nepali](https://github.com/opensource-nepal/py-nepali).

We'll try to include all the features provided in the aforementioned package. We'll be releasing features in parts to support all or most features given by `go`'s `time` package.

### Installing

To install this package use `go get`

```shell
$ go get -u github.com/opensource-nepal/go-nepali
```

Or if there is some error then, use `go install`

```shell
$ go install github.com/opensource-nepal/go-nepali
```

#### Usage

_NOTE: Currently this package is in beta version, so it only includes basic features like date conversion, formatting and parsing. Also, the output is read-only._

In this package, we provide 2 `go` packages, `nepalitime` and `dateConverter`.

1. `nepalitime`: The functionalities provided in `nepalitime` are described below:

   1. To get a `NepaliTime` object:

      ```go
      import "github.com/opensource-nepal/go-nepali/nepalitime"

      npTime, err := nepalitime.Date(2079,  10,  15,  14,  29,  6,  7)
      ```

      The `err` object could containing error if you pass in errorneous values into the `Date` function.
      
      Once you have the `NepaliTime` object, you will be able to access methods, some of which are described below:
      1. `GetEnglishTime()` -> Returns the corresponding English time
      2. `Date()` -> Returns year, month and day as separate return values
      3. `Clock()` -> Returns hour, minute and second as separate return values

   2. If you already have a `time.Time` object then, you can get the corresponding `NepaliTime` object using the function `FromEnglishTime`:

      ```go
      import "github.com/opensource-nepal/go-nepali/nepalitime"

      // just to ensure that the timezone is Asia/Kathmandu
      // else the time will be adjusted accordingly
      enTime := time.Date(2023, 1, 29, 14, 29, 6, 7, nepalitime.GetNepaliLocation())
      nt, err := nepalitime.FromEnglishTime(enTime)
      ```

   3. Use `Parse(value, format)` for [percent directives](#date-directives) or `ParseLayout(layout, value)` for [Go time layouts](#go-time-layouts).

      ```go
      import "github.com/opensource-nepal/go-nepali/nepalitime"

      datetimeStr := "2079/10/14"
      format := "%Y/%m/%d"

      npTime, err := nepalitime.Parse(datetimeStr, format)
      ```

   4. To get current Nepali time:

      ```go
      import "github.com/opensource-nepal/go-nepali/nepalitime"

      npTime := nepalitime.Now()
      ```

   5. To get the current English time in Nepal:

      ```go
      import "github.com/opensource-nepal/go-nepali/nepalitime"

      enTime := nepalitime.GetCurrentEnglishTime()
      ```
   
   6. To format the `NepaliTime` object to a string that you want.
      ```go
      
      import (
        "fmt"
        "github.com/opensource-nepal/go-nepali/nepalitime"
      )
      
      npTime, _ := nepalitime.Date(2079, 10, 15, 14, 29, 6, 123)
      fmt.Println(npTime.Format("%Y/%m/%d %H:%M:%S:%f"))
      ```
      _Please see [directives](#date-directives) section to know which directives we support._

2. `dateConverter`: The functionalities provided in `dateConverter` are described below:

   1. This is one of the core functionalities in which an English date(not an object) is converted to Nepali date in parts i.e. year, month, day in an array:

      ```go
      import "github.com/opensource-nepal/go-nepali/dateConverter"

      // npDate is an array of 3 length which contains
      // year, month and day sequential form
      npDate, err := dateConverter.EnglishToNepali(2023, 1, 28)
      ```

   2. To convert a Nepali date(not an object) to English date in parts i.e. year, month, day in an array:

      ```go
      import "github.com/opensource-nepal/go-nepali/dateConverter"

      // enDate is an array of 3 length which contains
      // year, month and day sequential form
      enDate, err := dateConverter.NepaliToEnglish(2087, 8, 10)
      ```

#### Go time layouts

Use the same [reference time](https://pkg.go.dev/time#Layout) as Go's `time` package.
`ParseLayout` takes the layout first, like `time.Parse`. Calendar fields use Bikram
Sambat (BS), so a date such as 32 Jestha is valid in years when Jestha has 32 days.

```go
const layout = "Jan 2, 2006 at 3:04pm (MST)"
nt, err := nepalitime.ParseLayout(layout, "Jes 32, 2081 at 6:05pm (NPT)")
if err != nil {
    panic(err)
}

fmt.Println(nt.FormatLayout(time.DateOnly))                 // 2081-02-32
fmt.Println(nt.FormatLayout("Monday, 2 January 2006"))       // Friday, 32 Jestha 2081
fmt.Println(nt.FormatLayout("15:04 -07:00"))                // 18:05 +05:45
fmt.Println(nt.GetEnglishTime().Format(time.DateOnly))      // 2024-06-14
```

- Parsing requires a year. `2006` reads four digits and `06` reads `00`–`99` as 2000–2099 BS. Omitted month and day default to 1; `002` and `__2` count days from 1 Baisakh.
- `January` uses full Nepali month names. `Jan` uses `Bai`, `Jes`, `Asa`, `Shr`, `Bhd`, `Asw`, `Kar`, `Man`, `Pou`, `Mag`, `Fal`, `Cha`. `Mon` and `Monday` use English weekday names.
- Times default to `Asia/Kathmandu`. An explicit offset or `Z` converts the result to Nepal time, which can change the date. `MST` accepts `NPT`, `UTC`, `GMT` and numeric names such as `+0545`.
- Invalid dates, conflicting offsets and nonexistent local times return a `*time.ParseError`. For example, on 17 Poush 2042 (1 January 1986) clocks advanced to 00:15. The date alone is valid, but `00:05` on that date is not a valid Nepal time.
- Use `nt.GetEnglishTime().Format(time.RFC3339)` for a Gregorian timestamp to send to other systems. `nt.FormatLayout(time.RFC3339)` uses the same layout with a **BS** date.

Both conversion directions cover 1 Baisakh 2000 through 30 Chaitra 2099 BS
(14 April 1943 through 13 April 2043). The table includes [provisional future
dates](https://github.com/opensource-nepal/node-nepali-datetime/issues/121).

#### Date Directives

| Directive | Meaning                                                  | Example                                  |
|-----------|----------------------------------------------------------|------------------------------------------|
| `%d`      | Day of the month as a zero-padded decimal number.        | 01, 02, …, 32                            |
| `%-d`     | Day of the month as a decimal number.                    | 1, 2, …, 32                              |
| `%m`      | Month as a zero-padded decimal number.                   | 01, 02, …, 12                            |
| `%-m`     | Month as a decimal number.                               | 1, 2, …, 12                              |
| `%B`      | Month as a string                                        | Baisakh, Jestha, ..., Chaitra            |
| `%A`      | Full name of day of the week                             | Sunday, Monday, ..., Saturday            |
| `%a`      | Half name of day of the week                             | Sun, Mon, ..., Sat                       |
| `%y`      | Year without century as a zero-padded decimal number.    | 00, 01, …, 99                            |
| `%-y`     | Year without century as a decimal number.                | 0, 1, …, 99                              |
| `%Y`      | Year with century as a zero-padded decimal number.       | 0001, 0002, …, 2078, 2079, …, 9998, 9999 |
| `%-Y`     | Year with century as a decimal number.                   | 1, 2, …, 2078, 2079, …, 9998, 9999       |
| `%H`      | Hour (24-hour clock) as a zero-padded decimal number.    | 00, 01, …, 23                            |
| `%-H`     | Hour (24-hour clock) as a decimal number.                | 0, 1, …, 23                              |
| `%I`      | Hour (12-hour clock) as a zero-padded decimal number.    | 01, 02, …, 12                            |
| `%-I`     | Hour (12-hour clock) as a decimal number.                | 1, 2, …, 12                              |
| `%p`      | Locale’s equivalent of either AM or PM.                  | AM, PM (en_US);<br><br>am, pm (de_DE)    |
| `%M`      | Minute as a zero-padded decimal number.                  | 00, 01, …, 59                            |
| `%-M`     | Minute as a decimal number.                              | 0, 1, …, 59                              |
| `%S`      | Second as a zero-padded decimal number.                  | 00, 01, …, 59                            |
| `%-S`     | Second as a decimal number.                              | 0, 1, …, 59                              |
| `%f`      | Nanosecond as a decimal number, zero-padded to 6 digits. | 000000, 000001, …, 999999                |
| `%-f`     | Nanosecond as a decimal number.                          | 0, 1, …, 999999                          |
| `%%`      | A literal `'%'` character.                               | %                                        |

## Contribution

We appreciate feedback and contribution to this package. To get started please see our [contribution guide](contributing.md)
