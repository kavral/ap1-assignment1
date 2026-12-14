package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	printBorrow(1, "Aruzhan")
	printBorrow(1, "Dias")
	printBorrow(42, "Dias")
	printBorrow(2, " ")

	unknownError := errors.New("database connection failed")
	code, message := Status(unknownError)
	fmt.Printf("unknown error: %d %s\n", code, message)

	fmt.Printf("checkWrong(true) == nil: %t\n", checkWrong(true) == nil)
	fmt.Printf("checkRight(true) == nil: %t\n", checkRight(true) == nil)
}

type Book struct {
	ID        int
	Title     string
	Available bool
}

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field   string
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

var catalog = map[int]*Book{
	1: {ID: 1, Title: "Айтматов", Available: true},
	2: {ID: 2, Title: "D. Dias", Available: false},
}

func FindBook(id int) (*Book, error) {
	book, ok := catalog[id]
	if !ok {
		return nil, &NotFoundError{ID: id}
	}

	return book, nil
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{
			Field:   "member",
			Problem: "must not be empty",
		}
	}

	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}

	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}

	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	if err == nil {
		return 200, "OK"
	}

	var notFound *NotFoundError
	var validation ValidationError

	switch {
	case errors.As(err, &notFound):
		return 404, "Not Found: " + err.Error()

	case errors.As(err, &validation):
		return 400, "Bad Request: " + err.Error()

	case errors.Is(err, ErrUnavailable):
		return 409, "Conflict: " + err.Error()

	default:
		return 500, "Internal Server Error"
	}
}

func checkWrong(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{ID: 0}
	}
	return e
}

func checkRight(ok bool) error {
	if ok {
		return nil
	}

	return &NotFoundError{ID: 0}
}

func printBorrow(id int, member string) {
	err := BorrowBook(id, member)
	code, message := Status(err)

	fmt.Printf("borrow(%d, %q): %d %s\n", id, member, code, message)
}
