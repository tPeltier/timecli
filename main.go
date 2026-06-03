package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	paths := resolvePaths()

	cfg, err := loadConfig(paths.ConfigFile)
	if err != nil {
		return err
	}

	db, err := openDB(paths.DBFile)
	if err != nil {
		return err
	}
	defer db.Close()

	if len(os.Args) < 2 {
		return runPicker(cfg, db)
	}

	switch os.Args[1] {
	case "status":
		return runStatus(db)

	case "report":
		fs := flag.NewFlagSet("report", flag.ContinueOnError)
		from := fs.String("from", "", "start date YYYY-MM-DD")
		to := fs.String("to", "", "end date YYYY-MM-DD")
		if err := fs.Parse(os.Args[2:]); err != nil {
			return err
		}
		return runReport(cfg, db, *from, *to)

	default:
		return fmt.Errorf("unknown subcommand %q — use: timecli [status|report]", os.Args[1])
	}
}
