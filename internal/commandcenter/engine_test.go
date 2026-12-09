package commandcenter

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDashboardSummarizesHotelOperationsForSelectedDate(t *testing.T) {
	dashboard, err := DefaultOperations().Dashboard(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.RoomCount != 5 || dashboard.OccupiedRooms != 2 || dashboard.OccupancyPercent != 40 {
		t.Fatalf("unexpected room KPIs: %+v", dashboard)
	}
	if dashboard.ArrivalsToday != 1 || dashboard.DeparturesToday != 1 {
		t.Fatalf("unexpected turnover counts: %+v", dashboard)
	}
	if dashboard.RoomsNeedingService != 2 || dashboard.OpenHousekeepingTasks != 2 || dashboard.OpenIncidents != 2 || dashboard.UrgentIncidents != 1 {
		t.Fatalf("unexpected service KPIs: %+v", dashboard)
	}
}

func TestValidateRejectsReservationWithUnknownRoom(t *testing.T) {
	operations := Operations{
		Reservations: []Reservation{{ID: "r1", Guest: "Guest", RoomID: "404", ArrivalDate: "2026-12-09", DepartureDate: "2026-12-10", Status: "confirmed"}},
	}
	if err := operations.Validate(); !errors.Is(err, ErrInvalidOperations) {
		t.Fatalf("Validate() error = %v, want invalid operations", err)
	}
}

func TestDashboardHandlerValidatesDateAndReturnsJSON(t *testing.T) {
	handler := NewHandler(DefaultOperations())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard?date=2026-12-09", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("GET response = %d, %q", response.Code, response.Header().Get("Content-Type"))
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard?date=yesterday", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid date status = %d, want 400", response.Code)
	}
}
