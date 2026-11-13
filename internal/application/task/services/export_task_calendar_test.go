package services

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func TestBuildTaskCalendar(t *testing.T) {
	start := time.Date(2026, time.November, 13, 1, 30, 0, 0, time.UTC)
	end := start.Add(90 * time.Minute)
	createdAt := start.Add(-24 * time.Hour)

	content := string(buildTaskCalendar([]*taskv1.TaskSummary{{
		Info: &typesv1.Task{
			Id:          42,
			Name:        "Inspect crane, zone A",
			Description: "Check cable; record result",
			Port:        &typesv1.LocationReference{Name: "Port Klang"},
			AssignedUser: &typesv1.UserReference{
				Username: "staff@example.com",
			},
			StartAt:   timestamppb.New(start),
			EndAt:     timestamppb.New(end),
			CreatedAt: timestamppb.New(createdAt),
		},
		LatestStatus: typesv1.TaskStatus_TASK_STATUS_ONGOING,
	}}))

	checks := []string{
		"BEGIN:VCALENDAR\r\n",
		"UID:task-42@harbour.local\r\n",
		"DTSTART:20261113T013000Z\r\n",
		"DTEND:20261113T030000Z\r\n",
		"SUMMARY:Inspect crane\\, zone A\r\n",
		"DESCRIPTION:Check cable\\; record result\\nAssigned to: staff@example.com\\nStatus: TASK_STATUS_ONGOING\r\n",
		"LOCATION:Port Klang\r\n",
		"END:VCALENDAR\r\n",
	}
	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Fatalf("calendar does not contain %q:\n%s", check, content)
		}
	}
}

func TestListTaskCalendarRejectsInvalidRange(t *testing.T) {
	start := timestamppb.New(time.Date(2026, time.November, 13, 0, 0, 0, 0, time.UTC))
	service := &TaskService{}

	_, err := service.ListTaskCalendar(t.Context(), 1, &taskv1.ListTaskCalendarRequest{
		Filter: &taskv1.TaskCalendarFilter{
			RangeStart: start,
			RangeEnd:   start,
		},
	})
	if err != ErrInvalidCalendarRange {
		t.Fatalf("ListTaskCalendar() error = %v, want %v", err, ErrInvalidCalendarRange)
	}
}
