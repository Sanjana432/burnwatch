package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

const maxTraceBytes = 256 * 1024

func parseTrace(input io.Reader) ([]bucket, error) {
	remaining := &io.LimitedReader{R: input, N: maxTraceBytes + 1}
	reader := csv.NewReader(remaining)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil || header[0] != "minute" || header[1] != "requests" || header[2] != "failures" {
		return nil, errors.New("use the CSV header minute,requests,failures")
	}
	data := make([]bucket, 0, 360)
	var previous time.Time
	for {
		row, err := reader.Read()
		if remaining.N == 0 {
			return nil, errors.New("trace exceeds 256 KiB")
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid CSV row: %w", err)
		}
		minute, timeErr := time.Parse(time.RFC3339, row[0])
		requests, reqErr := strconv.ParseInt(row[1], 10, 64)
		failures, failErr := strconv.ParseInt(row[2], 10, 64)
		if timeErr != nil || !minute.Truncate(time.Minute).Equal(minute) || !minute.After(previous) ||
			reqErr != nil || failErr != nil || requests < 0 || requests > 1_000_000_000 || failures < 0 || failures > requests {
			return nil, fmt.Errorf("record %d: use increasing minute timestamps and valid request counts", len(data)+1)
		}
		if len(data) >= 1440 {
			return nil, errors.New("use at most 1,440 minute buckets")
		}
		data = append(data, bucket{minute.UTC(), requests, failures})
		previous = minute
	}
	if len(data) == 0 {
		return nil, errors.New("add at least one data bucket")
	}
	return data, nil
}

func replay(args []string, output io.Writer) error {
	flags := flag.NewFlagSet("replay", flag.ContinueOnError)
	file := flags.String("trace", "-", "CSV filename or - for standard input")
	windowEnd := flags.String("end", "", "exclusive RFC3339 end minute")
	objective := flags.Int("objective", 9990, "success objective in basis points")
	if err := flags.Parse(args); err != nil {
		return err
	}
	end, err := time.Parse(time.RFC3339, *windowEnd)
	if err != nil || !end.Truncate(time.Minute).Equal(end) || flags.NArg() != 0 || *objective < 9000 || *objective > 9999 {
		return errors.New("use -end with an RFC3339 minute and an objective of 9000–9999 basis points")
	}
	source := os.Stdin
	if *file != "-" {
		source, err = os.Open(*file)
		if err != nil {
			return err
		}
		defer source.Close()
	}
	data, err := parseTrace(source)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(summarize(data, end.UTC(), *objective))
}
