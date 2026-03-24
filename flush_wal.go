package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/prometheus/prometheus/tsdb"
)

func main() {
	dbPath := "./input_dir"
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	db, err := tsdb.OpenDBReadOnly(dbPath, "", logger)
	if err != nil {
		fmt.Printf("Error opening DB: %v\n", err)
		return
	}
	err = db.FlushWAL("./output_dir")
	if err != nil {
		fmt.Printf("Error flushing WAL: %v\n", err)
		return
	}
}
