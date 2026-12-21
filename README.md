# Assignment 1. Library loans in Go

| Student | Group | Repository |
| --- | --- | --- |
| Bekali Aisyn| SE-2517 | https://github.com/BekaliAisyn/Aisyn_Bekali_A1_GO |

## Run the demonstration

Use Go 1.26 or later. Open the folder containing `go.mod` in GoLand or a terminal.
Run the tests and then start the program from that folder.

```sh
go test -v ./...
go run .
```

The program processes a fixed set of requests without asking for input.
Compare its 16 lines with `expected.txt`. At the end, both copies of Dune
are available and Solaris is on loan for 30 days.

## How the catalog works

The `catalog` package stores books and applies the loan rules. A book with
`LoanDays == 0` is available. A value from 1 to 30 records the agreed loan
period. The `main` package runs the demonstration and prints the results.
Its `describe` function only calls `Lookup` through the `Finder` interface,
so the same function works with the test finder in `main_test.go`.

The `books` slice keeps arrival order. The `index` map lets the catalog find
a book by ID without scanning the slice. On the first successful addition,
`Add` creates the map. Each new ID gets the current slice length as its
position before the book is appended. `Books()` copies the slice so callers
can edit or reorder the result safely.

In `pos, ok := c.index[id]`, the boolean distinguishes two cases that both
give position zero. ID 42 returns `0, true` because Dune arrived first.
ID 99 returns `0, false`, so `Lookup` returns `Book{}, false` before reading
the slice. ID 0 is also valid and occupies position 2 in the demonstration.

## Why the summary shows the final counts

Before adding any books, `main` registers `defer fmt.Println("CLOSED")`
and then `defer printSummary(&c)`. Go evaluates the arguments immediately.
It saves the string and the address of the catalog. When `main` returns,
the calls run in reverse order. `printSummary` reads the books through that
address after the final return, so it counts three books, two available and
one on loan. The first registered call prints `CLOSED` last.

## Additional checks

Both tests are in `catalog/loans_test.go`. Each starts with a fresh catalog.

| Starting state | Request | Expected result | Observed result and state |
| --- | --- | --- | --- |
| Solaris (ID 7) is on loan for 30 days. | `Borrow(7, 31)` | `INVALID_DAYS` takes priority over `ON_LOAN`. | Got `INVALID_DAYS`. Solaris kept its 30-day loan. |
| Dune (ID 0) was borrowed for 14 days and returned. | `Return(0)` again | `AVAILABLE` and zero loan days. | Got `AVAILABLE`. Dune still had zero loan days. A subsequent `Borrow(0, 1)` returned `OK` and set the period to one day. |

                                                                                                                                                                  
