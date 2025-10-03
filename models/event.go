package models

import (
	"time"
)

type Event struct {
	ID          int
	Name        string
	Description string
	Location    string
	DateTime    time.Time
	UserID      int
}

var events []Event = []Event{} //While dont have a database

func (e Event) Save() {
	//TODO: Save in to a databse
	events = append(events, e)
}

func GetAllEvents() []Event {
	return events
}
