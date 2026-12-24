package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/goccy/go-yaml"
	"github.com/yuce/go-clif"
	"github.com/yuce/go-tkl"
)

const (
	version = "0.3.0b1"
)

type Flags struct {
	Input     string            `clif:"Input file. Only .tkl files are supported (required)"`
	Output    string            `clif:"Output file. One of: .json, .yaml, or .toml (required)"`
	KeyValues map[string]string `clif:"Key=Values to replace placeholders."`
}

func loadTickle(flags Flags) (map[string]any, error) {
	b, err := os.ReadFile(flags.Input)
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	err = tkl.Parse(b, m,
		tkl.WithStringResolver(func(key string) (value string, ok bool) {
			v, ok := flags.KeyValues[key]
			return v, ok
		}),
	)
	if err != nil {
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
	_, err := clif.Parse(&flags,
		clif.WithProg("tickle-convert"),
		clif.WithHelp("Converts file1.tkl to file2.json"),
		clif.WithVersion(version),
	)
	if err != nil {
		if clif.IsEarlyExit(err) {
			return nil
		}
		return err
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
	m, err := loadTickle(flags)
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
