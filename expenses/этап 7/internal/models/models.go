package models

import "time"

type Category struct {
	ID   int
	Name string
}

type Expense struct {
	ID           int
	Amount       float64
	Description  string
	Date         time.Time
	CategoryID   int
	CategoryName string
	UserID       int
}

type User struct {
	ID           int
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}