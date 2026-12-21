package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

type pluginEntry struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Description  string                     `json:"description"`
	Author       string                     `json:"author"`
	Version      string                     `json:"version,omitempty"`
	Versions     json.RawMessage            `json:"versions,omitempty"`
	Repository   string                     `json:"repository,omitempty"`
	Logo         string                     `json:"logo,omitempty"`
	Homepage     string                     `json:"homepage,omitempty"`
	License      string                     `json:"license,omitempty"`
	Tags         []string                   `json:"tags,omitempty"`
	Locales      map[string]json.RawMessage `json:"locales,omitempty"`
	Install      json.RawMessage            `json:"install,omitempty"`
	AuthRequired bool                       `json:"auth_required,omitempty"`
}

type registryDoc struct {
	SchemaVersion int           `json:"schema_version"`
	Plugins       []pluginEntry `json:"plugins"`
}

func main() {
	checkOnly := flag.Bool("check", false, "verify registry.json matches generated output without modifying it")
	flag.Parse()

	if err := run(*checkOnly); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(checkOnly bool) error {
	officialDoc, err := readRegistryFile("official.json")
	if err != nil {
		return err
	}
	communityDoc, err := readRegistryFile("community.json")
	if err != nil {
		return err
	}

	combined := registryDoc{
		SchemaVersion: 2,
		Plugins:       make([]pluginEntry, 0, len(officialDoc.Plugins)+len(communityDoc.Plugins)),
	}

	// Invariant: cpamp-hq official plugins always appear strictly above community plugins.
	seen := make(map[string]struct{}, len(officialDoc.Plugins)+len(communityDoc.Plugins))
	for _, p := range officialDoc.Plugins {
		id := strings.TrimSpace(p.ID)
		if id != "" {
			if _, exists := seen[id]; exists {
				return fmt.Errorf("duplicate plugin id in official.json: %q", id)
			}
			seen[id] = struct{}{}
		}
		combined.Plugins = append(combined.Plugins, p)
	}

	for _, p := range communityDoc.Plugins {
		id := strings.TrimSpace(p.ID)
		if id != "" {
			if _, exists := seen[id]; exists {
				return fmt.Errorf("duplicate plugin id across official.json and community.json: %q", id)
			}
			seen[id] = struct{}{}
		}
		combined.Plugins = append(combined.Plugins, p)
	}

	out, err := marshalRegistry(combined)
	if err != nil {
		return fmt.Errorf("marshal registry.json: %w", err)
	}

	if checkOnly {
		existing, err := os.ReadFile("registry.json")
		if err != nil {
			return fmt.Errorf("read registry.json: %w", err)
		}
		if !bytes.Equal(existing, out) {
			return fmt.Errorf("registry.json is out of date; run `go run ./scripts/generate.go`")
		}
		fmt.Printf("registry.json is up to date (%d plugins: %d official, %d community)\n",
			len(combined.Plugins), len(officialDoc.Plugins), len(communityDoc.Plugins))
		return nil
	}

	if err := os.WriteFile("registry.json", out, 0o644); err != nil {
		return fmt.Errorf("write registry.json: %w", err)
	}
	fmt.Printf("generated registry.json with %d plugins (%d official, %d community)\n",
		len(combined.Plugins), len(officialDoc.Plugins), len(communityDoc.Plugins))
	return nil
}

func readRegistryFile(path string) (registryDoc, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return registryDoc{}, fmt.Errorf("read %s: %w", path, err)
	}
	var doc registryDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return registryDoc{}, fmt.Errorf("decode %s: %w", path, err)
	}
	if doc.Plugins == nil {
		return registryDoc{}, fmt.Errorf("%s: plugins must be a JSON array, not null", path)
	}
	return doc, nil
}

func marshalRegistry(doc registryDoc) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
