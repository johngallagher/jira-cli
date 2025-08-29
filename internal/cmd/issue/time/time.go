package time

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ankitpokhrel/jira-cli/api"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

const (
	helpText = `Time calculates the business hours spent in "In Progress" and "In Review" states.

Business hours are defined as 9 AM to 5 PM, Monday through Friday.
Returns zero values if the issue is not in a "Done" state.`

	examples = `$ jira issue time ISSUE-1

# Get the raw JSON data including changelog
$ jira issue time ISSUE-1 --raw`

	flagRaw       = "raw"
	flagDebug     = "debug"
	configProject = "project.key"

	messageFetchingData = "Fetching issue details and changelog..."
)

// NewCmdTime is a time command.
func NewCmdTime() *cobra.Command {
	cmd := cobra.Command{
		Use:   "time ISSUE-KEY",
		Short: "Calculate business hours spent in progress and review",
		Long:  helpText,
		Example: examples,
		Annotations: map[string]string{
			"help:args": "ISSUE-KEY\tIssue key, eg: ISSUE-1",
		},
		Args: cobra.MinimumNArgs(1),
		Run:  calculateTime,
	}

	cmd.Flags().Bool(flagRaw, false, "Print raw issue data with changelog")

	return &cmd
}

func calculateTime(cmd *cobra.Command, args []string) {
	raw, err := cmd.Flags().GetBool(flagRaw)
	cmdutil.ExitIfError(err)

	debug, err := cmd.Flags().GetBool(flagDebug)
	cmdutil.ExitIfError(err)

	key := cmdutil.GetJiraIssueKey(viper.GetString(configProject), args[0])

	if raw {
		printRawIssueData(key, debug)
		return
	}

	calculateBusinessHours(key, debug)
}

func printRawIssueData(key string, debug bool) {
	issue, err := func() (*jira.Issue, error) {
		s := cmdutil.Info(messageFetchingData)
		defer s.Stop()

		client := api.DefaultClient(debug)
		return api.ProxyGetIssueWithChangelog(client, key)
	}()
	cmdutil.ExitIfError(err)

	// Print raw JSON data
	data, err := json.MarshalIndent(issue, "", "  ")
	cmdutil.ExitIfError(err)
	fmt.Println(string(data))
}

func calculateBusinessHours(key string, debug bool) {
	issue, err := func() (*jira.Issue, error) {
		s := cmdutil.Info(messageFetchingData)
		defer s.Stop()

		client := api.DefaultClient(debug)
		return api.ProxyGetIssueWithChangelog(client, key)
	}()
	cmdutil.ExitIfError(err)

	result, err := jira.CalculateBusinessHours(issue)
	cmdutil.ExitIfError(err)

	// Display results
	fmt.Printf("Issue: %s\n", issue.Key)
	fmt.Printf("Status: %s\n", issue.Fields.Status.Name)
	
	if result.TotalHours == 0 {
		if !isIssueDone(issue) {
			fmt.Println("Issue is not in 'Done' status. Time calculation only applies to completed issues.")
		} else {
			fmt.Println("No time spent in 'In Progress' or 'In Review' states during business hours.")
		}
		return
	}

	fmt.Printf("\nBusiness Hours Summary:\n")
	fmt.Printf("Time in 'In Progress': %.2f hours\n", result.InProgressHours)
	fmt.Printf("Time in 'In Review': %.2f hours\n", result.InReviewHours)
	fmt.Printf("Total time: %.2f hours\n", result.TotalHours)
	
	// Convert to days if significant
	if result.TotalHours >= 8 {
		days := result.TotalHours / 8
		fmt.Printf("Total time: %.2f business days\n", days)
	}
}

// isIssueDone checks if the issue is in a "Done" status.
func isIssueDone(issue *jira.Issue) bool {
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