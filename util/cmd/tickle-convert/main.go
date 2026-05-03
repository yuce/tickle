package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"codeberg.org/yuce/go-clif"
	"codeberg.org/yuce/tickle/go-tickle"
	"github.com/BurntSushi/toml"
	"github.com/goccy/go-yaml"
)

const (
	version = "0.1.0b1"
)

type Flags struct {
	Input   string `clif:"Input file. Only .tkl files are supported"`
	Output  string `clif:"Output file. One of: .json, .yaml, or .toml"`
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

func convertToJSON(m map[string]any) ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

func convertToYAML(m map[string]any) ([]byte, error) {
	return yaml.Marshal(m)
}

func convertToTOML(m map[string]any) ([]byte, error) {
	return toml.Marshal(m)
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
	if flags.Input == "" {
		return errors.New("-Input is required")
	}
	if flags.Output == "" {
		return errors.New("-Output is required")
	}
	inExt := filepath.Ext(flags.Input)
	if inExt != ".tkl" && inExt != ".tickle" {
		return errors.New("only tickle (.tkl) files are supported as input")
	}
	m, err := loadTickle(flags.Input)
	if err != nil {
		return fmt.Errorf("loading file '%s': %w", flags.Input, err)
	}
	var b []byte
	outExt := filepath.Ext(flags.Output)
	switch outExt {
	case ".json":
		b, err = convertToJSON(m)
		if err != nil {
			return fmt.Errorf("converting to JSON: %w", err)
		}
	case ".yaml":
		b, err = convertToYAML(m)
		if err != nil {
			return fmt.Errorf("converting to YAML: %w", err)
		}
	case ".toml":
		b, err = convertToTOML(m)
		if err != nil {
			return fmt.Errorf("converting to TOML: %w", err)
		}
	default:
		return fmt.Errorf("unsupported extension: %s", outExt)
	}
	if err := os.WriteFile(flags.Output, b, 0600); err != nil {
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
