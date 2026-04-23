package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/prometheus/prometheus/tsdb"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input_dir> <output_dir>\n", os.Args[0])
		os.Exit(1)
	}
	dbPath := os.Args[1]
	outPath := os.Args[2]
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	db, err := tsdb.OpenDBReadOnly(dbPath, "", logger)
	if err != nil {
		fmt.Printf("Error opening DB: %v\n", err)
		return
	}
	err = db.FlushWAL(outPath)
	if err != nil {
		fmt.Printf("Error flushing WAL: %v\n", err)
		return
	}
}
