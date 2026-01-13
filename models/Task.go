package models

import "time"

type State int

const (
	Pending State = iota
	InProgress
	Completed
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      State     `json:"status"`
	Timestart   time.Time `json:"timestart"`
	Timeend     time.Time `json:"timeend"`
}
