package jira

import (
	"testing"
	"time"
)

func TestCalculateBusinessHours(t *testing.T) {
	tests := []struct {
		name     string
		issue    *Issue
		expected *BusinessHoursResult
	}{
		{
			name: "Issue not done - should return zero",
			issue: &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: "In Progress"},
				},
				Changelog: &Changelog{
					Histories: []History{
						{
							Created: "2024-01-15T10:00:00.000-0500",
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "To Do",
									ToString:   "In Progress",
								},
							},
						},
					},
				},
			},
			expected: &BusinessHoursResult{},
		},
		{
			name: "Issue done with no changelog - should return zero",
			issue: &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: "Done"},
				},
			},
			expected: &BusinessHoursResult{},
		},
		{
			name: "Issue done with valid transitions - should calculate hours",
			issue: &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: "Done"},
				},
				Changelog: &Changelog{
					Histories: []History{
						{
							Created: "2024-01-15T10:00:00.000-0500", // Monday 10 AM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "To Do",
									ToString:   "In Progress",
								},
							},
						},
						{
							Created: "2024-01-15T17:00:00.000-0500", // Monday 5 PM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Progress",
									ToString:   "In Review",
								},
							},
						},
						{
							Created: "2024-01-16T10:00:00.000-0500", // Tuesday 10 AM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Review",
									ToString:   "Done",
								},
							},
						},
					},
				},
			},
			expected: &BusinessHoursResult{
				InProgressHours: 7.0, // 10 AM to 5 PM = 7 hours
				InReviewHours:   1.0, // 9 AM to 10 AM Tuesday = 1 hour
				TotalHours:      8.0,
			},
		},
		{
			name: "Issue with weekend transitions - should exclude weekends",
			issue: &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: "Done"},
				},
				Changelog: &Changelog{
					Histories: []History{
						{
							Created: "2024-01-19T10:00:00.000-0500", // Friday 10 AM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "To Do",
									ToString:   "In Progress",
								},
							},
						},
						{
							Created: "2024-01-22T10:00:00.000-0500", // Monday 10 AM (skipping weekend)
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Progress",
									ToString:   "Done",
								},
							},
						},
					},
				},
			},
			expected: &BusinessHoursResult{
				InProgressHours: 8.0, // Friday 10 AM to 5 PM (7h) + Monday 9 AM to 10 AM (1h) = 8 hours
				InReviewHours:   0.0, // No review time
				TotalHours:      8.0,
			},
		},
		{
			name: "Issue with multiple transitions - should sum all periods",
			issue: &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: "Done"},
				},
				Changelog: &Changelog{
					Histories: []History{
						{
							Created: "2024-01-15T09:00:00.000-0500", // Monday 9 AM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "To Do",
									ToString:   "In Progress",
								},
							},
						},
						{
							Created: "2024-01-15T12:00:00.000-0500", // Monday 12 PM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Progress",
									ToString:   "In Review",
								},
							},
						},
						{
							Created: "2024-01-15T14:00:00.000-0500", // Monday 2 PM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Review",
									ToString:   "In Progress",
								},
							},
						},
						{
							Created: "2024-01-15T16:00:00.000-0500", // Monday 4 PM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Progress",
									ToString:   "In Review",
								},
							},
						},
						{
							Created: "2024-01-16T10:00:00.000-0500", // Tuesday 10 AM
							Items: []HistoryItem{
								{
									Field:      "status",
									FromString: "In Review",
									ToString:   "Done",
								},
							},
						},
					},
				},
			},
			expected: &BusinessHoursResult{
				InProgressHours: 5.0,  // 9 AM to 12 PM (3h) + 2 PM to 4 PM (2h) = 5h
				InReviewHours:   10.0, // 12 PM to 2 PM (2h) + 4 PM Monday to 10 AM Tuesday (8h) = 10h
				TotalHours:      15.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CalculateBusinessHours(tt.issue)
			if err != nil {
				t.Fatalf("CalculateBusinessHours() error = %v", err)
			}

			if result.InProgressHours != tt.expected.InProgressHours {
				t.Errorf("InProgressHours = %v, want %v", result.InProgressHours, tt.expected.InProgressHours)
			}
			if result.InReviewHours != tt.expected.InReviewHours {
				t.Errorf("InReviewHours = %v, want %v", result.InReviewHours, tt.expected.InReviewHours)
			}
			if result.TotalHours != tt.expected.TotalHours {
				t.Errorf("TotalHours = %v, want %v", result.TotalHours, tt.expected.TotalHours)
			}
		})
	}
}

func TestCalculateBusinessHoursBetween(t *testing.T) {
	tests := []struct {
		name     string
		start    time.Time
		end      time.Time
		expected float64
	}{
		{
			name:     "Same time - should return 0",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			expected: 0.0,
		},
		{
			name:     "End before start - should return 0",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
			expected: 0.0,
		},
		{
			name:     "Same day within business hours",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC), // Monday 10 AM
			end:      time.Date(2024, 1, 15, 15, 0, 0, 0, time.UTC), // Monday 3 PM
			expected: 5.0,
		},
		{
			name:     "Same day starting before business hours",
			start:    time.Date(2024, 1, 15, 7, 0, 0, 0, time.UTC),  // Monday 7 AM
			end:      time.Date(2024, 1, 15, 15, 0, 0, 0, time.UTC), // Monday 3 PM
			expected: 6.0,                                           // 9 AM to 3 PM = 6 hours
		},
		{
			name:     "Same day ending after business hours",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC), // Monday 10 AM
			end:      time.Date(2024, 1, 15, 19, 0, 0, 0, time.UTC), // Monday 7 PM
			expected: 7.0,                                           // 10 AM to 5 PM = 7 hours
		},
		{
			name:     "Two consecutive business days",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC), // Monday 10 AM
			end:      time.Date(2024, 1, 16, 10, 0, 0, 0, time.UTC), // Tuesday 10 AM
			expected: 8.0,                                           // Monday 10 AM to 5 PM (7h) + Tuesday 9 AM to 10 AM (1h) = 8h
		},
		{
			name:     "Weekend transition",
			start:    time.Date(2024, 1, 19, 10, 0, 0, 0, time.UTC), // Friday 10 AM
			end:      time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC), // Monday 10 AM
			expected: 8.0,                                           // Friday 10 AM to 5 PM (7h) + Monday 9 AM to 10 AM (1h) = 8 hours
		},
		{
			name:     "Multiple days with weekend",
			start:    time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC), // Monday 10 AM
			end:      time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC), // Next Monday 10 AM
			expected: 40.0,                                          // 7 business days * 8 hours - 1 hour (Monday 10 AM to 5 PM = 7h, rest are full days)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateBusinessHoursBetween(tt.start, tt.end)
			if result != tt.expected {
				t.Errorf("calculateBusinessHoursBetween() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestIsIssueDone(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{"Done status", "Done", true},
		{"Closed status", "Closed", true},
		{"Resolved status", "Resolved", true},
		{"Complete status", "Complete", true},
		{"Completed status", "Completed", true},
		{"In Progress status", "In Progress", false},
		{"To Do status", "To Do", false},
		{"In Review status", "In Review", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issue := &Issue{
				Fields: IssueFields{
					Status: struct {
						Name string `json:"name"`
					}{Name: tt.status},
				},
			}
			result := isIssueDone(issue)
			if result != tt.expected {
				t.Errorf("isIssueDone() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtractStatusTransitions(t *testing.T) {
	changelog := &Changelog{
		Histories: []History{
			{
				Created: "2024-01-15T10:00:00.000-0500",
				Items: []HistoryItem{
					{
						Field:      "status",
						FromString: "To Do",
						ToString:   "In Progress",
					},
					{
						Field:      "assignee",
						FromString: "",
						ToString:   "john.doe",
					},
				},
			},
			{
				Created: "2024-01-15T17:00:00.000-0500",
				Items: []HistoryItem{
					{
						Field:      "status",
						FromString: "In Progress",
						ToString:   "In Review",
					},
				},
			},
		},
	}

	transitions, err := extractStatusTransitions(changelog)
	if err != nil {
		t.Fatalf("extractStatusTransitions() error = %v", err)
	}

	if len(transitions) != 2 {
		t.Errorf("Expected 2 transitions, got %d", len(transitions))
	}

	expected := []StatusTransition{
		{
			From:      "To Do",
			To:        "In Progress",
			Timestamp: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
		},
		{
			From:      "In Progress",
			To:        "In Review",
			Timestamp: time.Date(2024, 1, 15, 17, 0, 0, 0, time.UTC),
		},
	}

	for i, transition := range transitions {
		if transition.From != expected[i].From {
			t.Errorf("Transition %d From = %v, want %v", i, transition.From, expected[i].From)
		}
		if transition.To != expected[i].To {
			t.Errorf("Transition %d To = %v, want %v", i, transition.To, expected[i].To)
		}
	}
}
