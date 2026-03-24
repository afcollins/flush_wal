package main

import (
    "fmt"
    "github.com/go-kit/log"
    "github.com/prometheus/prometheus/tsdb"
    "os"
)

func main() {
    dbPath := "./input_dir"
    logger := log.NewLogfmtLogger(log.NewSyncWriter(os.Stdout))
    db, err := tsdb.OpenDBReadOnly(dbPath, logger)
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
