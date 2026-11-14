package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *TaskService) ExportTaskCalendarICal(ctx context.Context, tenantID int64, request *taskv1.ExportTaskCalendarICalRequest) (*taskv1.ExportTaskCalendarICalResponse, error) {
	calendar, err := s.ListTaskCalendar(ctx, tenantID, &taskv1.ListTaskCalendarRequest{
		RangeStart:     request.GetRangeStart(),
		RangeEnd:       request.GetRangeEnd(),
		PortId:         request.GetPortId(),
		LatestStatus:   request.GetLatestStatus(),
		AssignedUserId: request.GetAssignedUserId(),
		Query:          request.Query,
	})
	if err != nil {
		return nil, err
	}

	return &taskv1.ExportTaskCalendarICalResponse{
		Ical: buildTaskCalendar(calendar.GetResults()),
	}, nil
}

func buildTaskCalendar(tasks []*taskv1.TaskSummary) string {
	var calendar strings.Builder
	writeCalendarLine(&calendar, "BEGIN:VCALENDAR")
	writeCalendarLine(&calendar, "VERSION:2.0")
	writeCalendarLine(&calendar, "PRODID:-//Harbour Management System//Daily Tasks//EN")
	writeCalendarLine(&calendar, "CALSCALE:GREGORIAN")
	writeCalendarLine(&calendar, "METHOD:PUBLISH")
	writeCalendarLine(&calendar, "X-WR-CALNAME:Harbour Daily Tasks")

	for _, summary := range tasks {
		task := summary.GetInfo()
		if task == nil || task.GetEndAt() == nil {
			continue
		}

		writeCalendarLine(&calendar, "BEGIN:VEVENT")
		writeCalendarLine(&calendar, fmt.Sprintf("UID:task-%d@harbour.local", task.GetId()))
		writeCalendarLine(&calendar, "DTSTAMP:"+calendarDateTime(task.GetCreatedAt().AsTime()))
		writeCalendarLine(&calendar, "SUMMARY:"+escapeCalendarText(task.GetName()))
		writeCalendarLine(&calendar, "DESCRIPTION:"+escapeCalendarText(calendarDescription(task, summary.GetLatestStatus())))
		writeCalendarLine(&calendar, "LOCATION:"+escapeCalendarText(task.GetPort().GetName()))
		writeCalendarLine(&calendar, fmt.Sprintf("X-HARBOUR-TASK-ID:%d", task.GetId()))
		writeCalendarLine(&calendar, "X-HARBOUR-TASK-STATUS:"+summary.GetLatestStatus().String())

		if task.GetStartAt() == nil {
			endAt := task.GetEndAt().AsTime().UTC()
			writeCalendarLine(&calendar, "DTSTART;VALUE=DATE:"+endAt.Format("20060102"))
			writeCalendarLine(&calendar, "DTEND;VALUE=DATE:"+endAt.AddDate(0, 0, 1).Format("20060102"))
		} else {
			writeCalendarLine(&calendar, "DTSTART:"+calendarDateTime(task.GetStartAt().AsTime()))
			writeCalendarLine(&calendar, "DTEND:"+calendarDateTime(task.GetEndAt().AsTime()))
		}
		writeCalendarLine(&calendar, "END:VEVENT")
	}

	writeCalendarLine(&calendar, "END:VCALENDAR")
	return calendar.String()
}

func calendarDescription(task *typesv1.Task, status typesv1.TaskStatus) string {
	assignee := ""
	if task.GetAssignedUser() != nil {
		assignee = task.GetAssignedUser().GetUsername()
	}
	return fmt.Sprintf("%s\nAssigned to: %s\nStatus: %s", task.GetDescription(), assignee, status.String())
}

func calendarDateTime(value time.Time) string {
	return value.UTC().Format("20060102T150405Z")
}

func escapeCalendarText(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		";", "\\;",
		",", "\\,",
		"\r\n", "\\n",
		"\n", "\\n",
	)
	return replacer.Replace(value)
}

func writeCalendarLine(calendar *strings.Builder, line string) {
	calendar.WriteString(line)
	calendar.WriteString("\r\n")
}
