package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	book, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available := 0
	for _, book := range books {
		if book.LoanDays == 0 {
			available++
		}
	}
	fmt.Println("TOTAL", len(books), "AVAILABLE", available, "ON_LOAN", len(books)-available)
}

func main() {
	var c catalog.Catalog
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	arrivals := []catalog.Book{
		{ID: 42, Title: "Dune"},
		{ID: 7, Title: "Solaris"},
		{ID: 42, Title: "Other"},
		{ID: 0, Title: "Dune"},
	}
	for _, book := range arrivals {
		added := c.Add(book.ID, book.Title)
		fmt.Println("ADD", book.ID, added)
	}

	requests := []struct{ id, days int }{
		{42, 14}, {42, 7}, {7, 0}, {99, 10}, {7, 30},
	}
	for _, request := range requests {
		result := c.Borrow(request.id, request.days)
		fmt.Println("BORROW", request.id, request.days, result)
	}

	returnID := 42
	fmt.Println("RETURN", returnID, c.Return(returnID))
	for _, book := range c.Books() {
		fmt.Println(describe(&c, book.ID))
	}
	fmt.Println(describe(&c, 99))
}
