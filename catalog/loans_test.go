package catalog_test

import (
	"testing"

	"example.com/assignment1/catalog"
)

func TestInvalidPeriodOnActiveLoan(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	if c.Borrow(7, 30) != "OK" {
		t.Fatal("could not start the 30-day loan")
	}

	if got := c.Borrow(7, 31); got != "INVALID_DAYS" {
		t.Fatalf("Borrow(7, 31) returned %q, want INVALID_DAYS", got)
	}
	want := catalog.Book{ID: 7, Title: "Solaris", LoanDays: 30}
	if book, ok := c.Lookup(7); !ok || book != want {
		t.Fatalf("rejected request changed the original loan: %v", book)
	}
}

func TestSecondReturnAndNewLoan(t *testing.T) {
	var c catalog.Catalog
	c.Add(0, "Dune")
	if c.Borrow(0, 14) != "OK" || c.Return(0) != "OK" {
		t.Fatal("could not borrow and return book 0")
	}

	if got := c.Return(0); got != "AVAILABLE" {
		t.Fatalf("second Return(0) returned %q, want AVAILABLE", got)
	}
	want := catalog.Book{ID: 0, Title: "Dune"}
	if book, ok := c.Lookup(0); !ok || book != want {
		t.Fatalf("expected Dune to stay available, got %v", book)
	}

	if got := c.Borrow(0, 1); got != "OK" {
		t.Fatalf("new loan returned %q, want OK", got)
	}
	if book, ok := c.Lookup(0); !ok || book.LoanDays != 1 {
		t.Fatalf("expected a one-day loan, got %v", book)
	}
}
