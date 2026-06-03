package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func promptDate(label string) (string, error) {
	fmt.Printf("%s (YYYY-MM-DD): ", label)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(line)
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date %q: expected YYYY-MM-DD", s)
	}
	return s, nil
}

// shortDate returns the MM-DD portion for column headers.
func shortDate(d string) string {
	if len(d) == 10 {
		return d[5:] // MM-DD
	}
	return d
}

func runReport(cfg *Config, db *sql.DB, from, to string) error {
	var err error
	if from == "" {
		from, err = promptDate("From")
		if err != nil {
			return err
		}
	}
	if to == "" {
		to, err = promptDate("To")
		if err != nil {
			return err
		}
	}

	// Build billable lookup from config.
	billableMap := map[string]bool{}
	for _, j := range cfg.Jobs {
		billableMap[j.Name] = j.Billable
	}

	rows, dates, err := queryReport(db, from, to)
	if err != nil {
		return fmt.Errorf("query report: %w", err)
	}
	if len(rows) == 0 {
		fmt.Println("No sessions found for that period")
		return nil
	}

	fmt.Printf("\n%s to %s\n\n", from, to)

	type jobGroup struct {
		name     string
		billable bool
		rows     []ReportRow
	}

	var billableGroups, nonBillableGroups []jobGroup
	billableIdx := map[string]int{}
	nonBillableIdx := map[string]int{}

	for _, r := range rows {
		isBillable := billableMap[r.JobName]
		if isBillable {
			if i, ok := billableIdx[r.JobName]; ok {
				billableGroups[i].rows = append(billableGroups[i].rows, r)
			} else {
				billableIdx[r.JobName] = len(billableGroups)
				billableGroups = append(billableGroups, jobGroup{name: r.JobName, billable: true, rows: []ReportRow{r}})
			}
		} else {
			if i, ok := nonBillableIdx[r.JobName]; ok {
				nonBillableGroups[i].rows = append(nonBillableGroups[i].rows, r)
			} else {
				nonBillableIdx[r.JobName] = len(nonBillableGroups)
				nonBillableGroups = append(nonBillableGroups, jobGroup{name: r.JobName, billable: false, rows: []ReportRow{r}})
			}
		}
	}

	// Each date column: "  MM-DD  N.N" = 2 + 5 + 2 + 3 = ~12 chars; we use 12 per date.
	const dayWidth = 12
	separator := strings.Repeat("─", 16+dayWidth*len(dates))

	printGroup := func(g jobGroup, nameLabel string) {
		fmt.Printf("%s\n", nameLabel)

		totals := make(map[string]float64, len(dates))
		for _, r := range g.rows {
			fmt.Printf("  %-13s", r.TaskName)
			for _, d := range dates {
				h := r.DateHours[d]
				totals[d] += h
				fmt.Printf("  %s %4.1f", shortDate(d), h)
			}
			fmt.Println()
		}

		fmt.Printf("  %s\n", separator)

		fmt.Printf("  %-13s", "Total")
		for _, d := range dates {
			fmt.Printf("  %s %4.1f", shortDate(d), totals[d])
		}
		fmt.Println()
		fmt.Println()
	}

	for _, g := range billableGroups {
		printGroup(g, g.name)
	}

	if len(nonBillableGroups) > 0 {
		fmt.Printf("%s\n\n", separator)
		for _, g := range nonBillableGroups {
			printGroup(g, fmt.Sprintf("%s (not billable)", g.name))
		}
	}

	return nil
}
