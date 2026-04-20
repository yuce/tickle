package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"codeberg.org/yuce/go-clif"
	"codeberg.org/yuce/tickle/go-tickle"
)

const (
	version = "0.1.0b1"
)

type Flags struct {
	Input   string `clif:"Input file. Only .tkl files are supported"`
	Output  string `clif:"Output file. Only .json files are supported"`
	Version bool   `clif:"Show version and exit"`
}

func loadTickle(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	if err := tickle.Parse(b, m); err != nil {
		return nil, err
	}
	return m, nil
}

func saveJSON(path string, m map[string]any) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func main1() error {
	var flags Flags
	_, err := clif.Parse(&flags, os.Args[1:],
		clif.WithProg("tickle-convert"),
		clif.WithHelp("Converts file1.tkl to file2.json"),
	)
	if err != nil {
		if errors.Is(err, clif.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.Version {
		fmt.Println(version)
		return nil
	}
	inExt := filepath.Ext(flags.Input)
	if inExt != ".tkl" && inExt != ".tickle" {
		return errors.New("only tickle (.tkl) files are supported as input")
	}
	outExt := filepath.Ext(flags.Output)
	if outExt != ".json" {
		return errors.New("only JSON (.json) files are supported as output")
	}
	m, err := loadTickle(flags.Input)
	if err != nil {
		return fmt.Errorf("loading file '%s': %w", flags.Input, err)
	}
	if err := saveJSON(flags.Output, m); err != nil {
		return fmt.Errorf("saving file '%s': %w", flags.Output, err)
	}
	return nil
}

func main() {
	if err := main1(); err != nil {
		fmt.Fprintf(os.Stderr, "ERR: %s\n", err.Error())
		os.Exit(1)
	}
}
