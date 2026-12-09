package commandcenter

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidOperations = errors.New("invalid hospitality operations data")

type Room struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Floor  int    `json:"floor"`
}

type Reservation struct {
	ID            string `json:"id"`
	Guest         string `json:"guest"`
	RoomID        string `json:"roomId"`
	ArrivalDate   string `json:"arrivalDate"`
	DepartureDate string `json:"departureDate"`
	Status        string `json:"status"`
}

type HousekeepingTask struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Task   string `json:"task"`
	Status string `json:"status"`
}

type ServiceIncident struct {
	ID          string `json:"id"`
	RoomID      string `json:"roomId"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
}

type Operations struct {
	Rooms        []Room             `json:"rooms"`
	Reservations []Reservation      `json:"reservations"`
	Housekeeping []HousekeepingTask `json:"housekeeping"`
	Incidents    []ServiceIncident  `json:"incidents"`
}

type Dashboard struct {
	RoomCount             int     `json:"roomCount"`
	OccupiedRooms         int     `json:"occupiedRooms"`
	OccupancyPercent      float64 `json:"occupancyPercent"`
	ArrivalsToday         int     `json:"arrivalsToday"`
	DeparturesToday       int     `json:"departuresToday"`
	RoomsNeedingService   int     `json:"roomsNeedingService"`
	OpenHousekeepingTasks int     `json:"openHousekeepingTasks"`
	OpenIncidents         int     `json:"openIncidents"`
	UrgentIncidents       int     `json:"urgentIncidents"`
}

func DefaultOperations() Operations {
	return Operations{
		Rooms: []Room{
			{ID: "101", Type: "king", Status: "occupied", Floor: 1},
			{ID: "102", Type: "queen", Status: "ready", Floor: 1},
			{ID: "201", Type: "suite", Status: "occupied", Floor: 2},
			{ID: "202", Type: "queen", Status: "dirty", Floor: 2},
			{ID: "301", Type: "king", Status: "maintenance", Floor: 3},
		},
		Reservations: []Reservation{
			{ID: "res-501", Guest: "Taylor Reed", RoomID: "101", ArrivalDate: "2026-12-08", DepartureDate: "2026-12-09", Status: "in_house"},
			{ID: "res-502", Guest: "Jordan Lee", RoomID: "201", ArrivalDate: "2026-12-07", DepartureDate: "2026-12-11", Status: "in_house"},
			{ID: "res-503", Guest: "Alex Kim", RoomID: "102", ArrivalDate: "2026-12-09", DepartureDate: "2026-12-12", Status: "confirmed"},
			{ID: "res-504", Guest: "Sam Rivera", RoomID: "202", ArrivalDate: "2026-12-08", DepartureDate: "2026-12-09", Status: "confirmed"},
		},
		Housekeeping: []HousekeepingTask{
			{ID: "hk-701", RoomID: "202", Task: "Turnover clean", Status: "in_progress"},
			{ID: "hk-702", RoomID: "101", Task: "Evening turndown", Status: "open"},
			{ID: "hk-703", RoomID: "102", Task: "Restock amenities", Status: "complete"},
		},
		Incidents: []ServiceIncident{
			{ID: "inc-801", RoomID: "201", Description: "Guest reports air conditioning noise", Priority: "urgent", Status: "open"},
			{ID: "inc-802", RoomID: "301", Description: "Replace bathroom extractor", Priority: "normal", Status: "in_progress"},
		},
	}
}

func (o Operations) Validate() error {
	rooms := make(map[string]Room, len(o.Rooms))
	for _, room := range o.Rooms {
		if room.ID == "" || room.Type == "" || room.Floor < 0 {
			return fmt.Errorf("%w: room requires id and type and a non-negative floor", ErrInvalidOperations)
		}
		if _, exists := rooms[room.ID]; exists {
			return fmt.Errorf("%w: duplicate room %q", ErrInvalidOperations, room.ID)
		}
		switch room.Status {
		case "ready", "occupied", "dirty", "maintenance":
		default:
			return fmt.Errorf("%w: room %q has unsupported status", ErrInvalidOperations, room.ID)
		}
		rooms[room.ID] = room
	}
	reservations := make(map[string]struct{}, len(o.Reservations))
	for _, reservation := range o.Reservations {
		if reservation.ID == "" || reservation.Guest == "" {
			return fmt.Errorf("%w: reservation requires an id and guest", ErrInvalidOperations)
		}
		if _, exists := reservations[reservation.ID]; exists {
			return fmt.Errorf("%w: duplicate reservation %q", ErrInvalidOperations, reservation.ID)
		}
		reservations[reservation.ID] = struct{}{}
		if _, exists := rooms[reservation.RoomID]; !exists {
			return fmt.Errorf("%w: reservation %q references unknown room", ErrInvalidOperations, reservation.ID)
		}
		arrival, err := time.Parse("2006-01-02", reservation.ArrivalDate)
		if err != nil {
			return fmt.Errorf("%w: reservation %q has invalid arrival date", ErrInvalidOperations, reservation.ID)
		}
		departure, err := time.Parse("2006-01-02", reservation.DepartureDate)
		if err != nil || !departure.After(arrival) {
			return fmt.Errorf("%w: reservation %q has invalid departure date", ErrInvalidOperations, reservation.ID)
		}
		switch reservation.Status {
		case "confirmed", "in_house", "checked_out", "cancelled":
		default:
			return fmt.Errorf("%w: reservation %q has unsupported status", ErrInvalidOperations, reservation.ID)
		}
	}
	tasks := make(map[string]struct{}, len(o.Housekeeping))
	for _, task := range o.Housekeeping {
		if task.ID == "" || task.Task == "" {
			return fmt.Errorf("%w: housekeeping task requires an id and description", ErrInvalidOperations)
		}
		if _, exists := tasks[task.ID]; exists {
			return fmt.Errorf("%w: duplicate housekeeping task %q", ErrInvalidOperations, task.ID)
		}
		tasks[task.ID] = struct{}{}
		if _, exists := rooms[task.RoomID]; !exists {
			return fmt.Errorf("%w: housekeeping task %q references unknown room", ErrInvalidOperations, task.ID)
		}
		if task.Status != "open" && task.Status != "in_progress" && task.Status != "complete" {
			return fmt.Errorf("%w: housekeeping task %q has unsupported status", ErrInvalidOperations, task.ID)
		}
	}
	incidents := make(map[string]struct{}, len(o.Incidents))
	for _, incident := range o.Incidents {
		if incident.ID == "" || incident.Description == "" {
			return fmt.Errorf("%w: service incident requires an id and description", ErrInvalidOperations)
		}
		if _, exists := incidents[incident.ID]; exists {
			return fmt.Errorf("%w: duplicate incident %q", ErrInvalidOperations, incident.ID)
		}
		incidents[incident.ID] = struct{}{}
		if _, exists := rooms[incident.RoomID]; !exists {
			return fmt.Errorf("%w: incident %q references unknown room", ErrInvalidOperations, incident.ID)
		}
		if incident.Priority != "urgent" && incident.Priority != "high" && incident.Priority != "normal" {
			return fmt.Errorf("%w: incident %q has unsupported priority", ErrInvalidOperations, incident.ID)
		}
		if incident.Status != "open" && incident.Status != "in_progress" && incident.Status != "resolved" {
			return fmt.Errorf("%w: incident %q has unsupported status", ErrInvalidOperations, incident.ID)
		}
	}
	return nil
}

func (o Operations) Dashboard(date time.Time) (Dashboard, error) {
	if err := o.Validate(); err != nil {
		return Dashboard{}, err
	}
	dateKey := date.Format("2006-01-02")
	result := Dashboard{RoomCount: len(o.Rooms)}
	for _, room := range o.Rooms {
		if room.Status == "occupied" {
			result.OccupiedRooms++
		}
		if room.Status == "dirty" || room.Status == "maintenance" {
			result.RoomsNeedingService++
		}
	}
	if result.RoomCount > 0 {
		result.OccupancyPercent = 100 * float64(result.OccupiedRooms) / float64(result.RoomCount)
	}
	for _, reservation := range o.Reservations {
		if reservation.Status == "confirmed" && reservation.ArrivalDate == dateKey {
			result.ArrivalsToday++
		}
		if reservation.Status == "in_house" && reservation.DepartureDate == dateKey {
			result.DeparturesToday++
		}
	}
	for _, task := range o.Housekeeping {
		if task.Status != "complete" {
			result.OpenHousekeepingTasks++
		}
	}
	for _, incident := range o.Incidents {
		if incident.Status == "resolved" {
			continue
		}
		result.OpenIncidents++
		if incident.Priority == "urgent" {
			result.UrgentIncidents++
		}
	}
	return result, nil
}
