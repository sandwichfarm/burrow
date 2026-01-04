package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sandwich/burrow/internal/contracts"
	"github.com/sandwich/burrow/internal/scrape"
)

type analyzerInput struct {
	URL      string             `json:"url"`
	HTML     string             `json:"html"`
	Contract contracts.Contract `json:"contract"`
}

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	var in analyzerInput
	if err := json.Unmarshal(b, &in); err != nil {
		return fmt.Errorf("invalid input JSON: %w", err)
	}

	in.Contract.UpdatedAt = time.Now().UTC()
	in.Contract.UpsertEndpoints(scrape.ExtractEndpoints(in.HTML, in.URL))

	if err := contracts.Validate(in.Contract); err != nil {
		return err
	}

	out, err := json.MarshalIndent(in.Contract, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	_, err = os.Stdout.Write(out)
	return err
}

