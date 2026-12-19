package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCopilotPluginIsRegisteredWithItsOnDemandSkill(t *testing.T) {
	marketplaceData, err := os.ReadFile(filepath.Join(".github", "plugin", "marketplace.json"))
	if err != nil {
		t.Fatalf("reading plugin marketplace: %v", err)
	}

	var marketplace struct {
		Plugins []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			Source  string `json:"source"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(marketplaceData, &marketplace); err != nil {
		t.Fatalf("decoding plugin marketplace: %v", err)
	}

	var entry *struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Source  string `json:"source"`
	}
	for i := range marketplace.Plugins {
		if marketplace.Plugins[i].Name == "git-for-ai" {
			entry = &marketplace.Plugins[i]
			break
		}
	}
	if entry == nil {
		t.Fatal("marketplace does not register the git-for-ai plugin")
	}

	manifestPath := filepath.Join(entry.Source, "plugin.json")
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("reading plugin manifest %q: %v", manifestPath, err)
	}

	var manifest struct {
		Schema      string `json:"$schema"`
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("decoding plugin manifest: %v", err)
	}
	if manifest.Schema != "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" {
		t.Fatalf("plugin manifest declares schema %q", manifest.Schema)
	}
	if manifest.Name != entry.Name || manifest.Version != entry.Version {
		t.Fatalf("marketplace entry (%s, %s) does not match manifest (%s, %s)", entry.Name, entry.Version, manifest.Name, manifest.Version)
	}
	if manifest.Description == "" {
		t.Fatal("plugin manifest has no description")
	}

	skillPath := filepath.Join(entry.Source, "skills", "git-for-ai", "SKILL.md")
	if info, err := os.Stat(skillPath); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("expected regular skill file at %q, err=%v", skillPath, err)
	}

	hookPath := filepath.Join(entry.Source, "com.github.copilot", "hooks", "hooks.json")
	if _, err := os.Stat(hookPath); err == nil {
		t.Fatalf("on-demand plugin unexpectedly bundles a lifecycle hook at %q", hookPath)
	} else if !os.IsNotExist(err) {
		t.Fatalf("checking for lifecycle hook %q: %v", hookPath, err)
	}
}
