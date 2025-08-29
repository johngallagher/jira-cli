package jira

import (
	"fmt"
	"time"
)

const (
	businessStartHour = 9  // 9 AM
	businessEndHour   = 17 // 5 PM (17:00)
)

// StatusTransition represents a transition between statuses with timestamp.
type StatusTransition struct {
	From      string
	To        string
	Timestamp time.Time
}

// BusinessHoursResult holds the calculated business hours.
type BusinessHoursResult struct {
	InProgressHours float64
	InReviewHours   float64
	TotalHours      float64
}

// CalculateBusinessHours calculates time spent in "In Progress" and "In Review" states during business hours.
// Business hours are defined as 9 AM to 5 PM, Monday through Friday.
// Returns zero values if the issue is not in a "Done" state.
func CalculateBusinessHours(issue *Issue) (*BusinessHoursResult, error) {
	if issue.Changelog == nil {
		return &BusinessHoursResult{}, nil
	}

	// Check if issue is done
	if !isIssueDone(issue) {
		return &BusinessHoursResult{}, nil
	}

	// Extract status transitions
	transitions, err := extractStatusTransitions(issue.Changelog)
	if err != nil {
		return nil, err
	}

	// Calculate time spent in each state
	inProgressHours := calculateTimeInStatus(transitions, "In Progress", "In Review")
	inReviewHours := calculateTimeInStatus(transitions, "In Review", "Done")

	return &BusinessHoursResult{
		InProgressHours: inProgressHours,
		InReviewHours:   inReviewHours,
		TotalHours:      inProgressHours + inReviewHours,
	}, nil
}

// isIssueDone checks if the issue is in a "Done" status.
func isIssueDone(issue *Issue) bool {
	status := issue.Fields.Status.Name
	// Common done statuses in Jira
	doneStatuses := []string{"Done", "Closed", "Resolved", "Complete", "Completed"}

	for _, doneStatus := range doneStatuses {
		if status == doneStatus {
			return true
		}
	}
	return false
}

// extractStatusTransitions extracts all status transitions from the changelog.
func extractStatusTransitions(changelog *Changelog) ([]StatusTransition, error) {
	var transitions []StatusTransition

	for _, history := range changelog.Histories {
		timestamp, err := parseJiraTimestamp(history.Created)
		if err != nil {
			continue // Skip invalid timestamps
		}

		for _, item := range history.Items {
			if item.Field == "status" {
				transitions = append(transitions, StatusTransition{
					From:      item.FromString,
					To:        item.ToString,
					Timestamp: timestamp,
				})
			}
		}
	}

	return transitions, nil
}

// calculateTimeInStatus calculates business hours spent between entering fromStatus and leaving it to toStatus.
func calculateTimeInStatus(transitions []StatusTransition, fromStatus, toStatus string) float64 {
	var totalHours float64

	for i := 0; i < len(transitions); i++ {
		// Find transition into the target status
		if transitions[i].To == fromStatus {
			enterTime := transitions[i].Timestamp

			// Find the next transition out of this status
			var exitTime time.Time
			found := false
			for j := i + 1; j < len(transitions); j++ {
				if transitions[j].From == fromStatus {
					exitTime = transitions[j].Timestamp
					found = true
					break
				}
			}

			// If we found an exit transition, calculate the time
			// We count the time spent in the status regardless of where it goes next
			if found {
				hours := calculateBusinessHoursBetween(enterTime, exitTime)
				totalHours += hours
			}
		}
	}

	return totalHours
}

// getExitTransitionIndex finds the index of the exit transition from a status.
func getExitTransitionIndex(transitions []StatusTransition, startIndex int, status string) int {
	for j := startIndex + 1; j < len(transitions); j++ {
		if transitions[j].From == status {
			return j
		}
	}
	return -1
}

// calculateBusinessHoursBetween calculates business hours between two timestamps.
func calculateBusinessHoursBetween(start, end time.Time) float64 {
	if end.Before(start) || end.Equal(start) {
		return 0
	}

	// Get the timezone offset from the start time and convert to local time
	_, startOffset := start.Zone()
	location := time.FixedZone("", startOffset)

	// Convert timestamps to local time for calculation
	startLocal := start.In(location)
	endLocal := end.In(location)

	totalHours := 0.0
	current := startLocal

	// Iterate through each day between start and end
	for current.Before(endLocal) {
		// Skip weekends
		if current.Weekday() == time.Saturday || current.Weekday() == time.Sunday {
			current = current.AddDate(0, 0, 1).Truncate(24 * time.Hour)
			continue
		}

		// Calculate business hours for this day using the timezone offset
		dayStart := time.Date(current.Year(), current.Month(), current.Day(), businessStartHour, 0, 0, 0, location)
		dayEnd := time.Date(current.Year(), current.Month(), current.Day(), businessEndHour, 0, 0, 0, location)

		// Determine the effective start time for this day
		effectiveStart := dayStart
		if current.After(dayStart) {
			effectiveStart = current
		}

		// Determine the effective end time for this day
		effectiveEnd := dayEnd
		if endLocal.Before(dayEnd) && endLocal.Day() == current.Day() {
			effectiveEnd = endLocal
		}

		// If effective start is before business hours, set it to business start
		if effectiveStart.Before(dayStart) {
			effectiveStart = dayStart
		}

		// If effective end is after business hours, set it to business end
		if effectiveEnd.After(dayEnd) {
			effectiveEnd = dayEnd
		}

		// Only count if we have valid business hours on this day
		if effectiveStart.Before(effectiveEnd) {
			duration := effectiveEnd.Sub(effectiveStart)
			totalHours += duration.Hours()
		}

		// Move to next day
		current = current.AddDate(0, 0, 1).Truncate(24 * time.Hour)
	}

	return totalHours
}

// parseJiraTimestamp parses Jira timestamp strings into time.Time.
func parseJiraTimestamp(timestamp string) (time.Time, error) {
	// Try different Jira timestamp formats
	formats := []string{
		RFC3339MilliLayout,
		RFC3339,
		"2006-01-02T15:04:05.000Z0700",
		"2006-01-02T15:04:05.000Z",
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timestamp); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse timestamp: %s", timestamp)
}
