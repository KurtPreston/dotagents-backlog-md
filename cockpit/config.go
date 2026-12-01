package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

// PluginConfig holds the subset of dotagents-backlog-md's config.jsonc used by the cockpit.
type PluginConfig struct {
	Cockpit struct {
		Enabled     *bool  `json:"enabled"`
		Port        int    `json:"port"`
		ShepherdURL string `json:"shepherdUrl"`
		PollSeconds int    `json:"pollSeconds"`
	} `json:"cockpit"`
	GitHub struct {
		Accounts map[string]string `json:"accounts"`
	} `json:"github"`
}

var trailingCommaPattern = regexp.MustCompile(`,(\s*[}\]])`)

// LoadPluginConfig reads a JSONC config file, returning empty defaults if missing.
func LoadPluginConfig(path string) (PluginConfig, error) {
	var cfg PluginConfig
	if path == "" {
		return cfg, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}

	// Strip // line comments (outside strings) and trailing commas for JSONC support
	cleaned := stripJSONC(string(raw))
	if err := json.Unmarshal([]byte(cleaned), &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// stripJSONC removes // comments outside quoted strings and trailing commas.
func stripJSONC(src string) string {
	var out strings.Builder
	out.Grow(len(src))
	inString := false
	escaped := false

	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inString {
			out.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			out.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(src) && src[i+1] == '/' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			if i < len(src) {
				out.WriteByte('\n')
			}
			continue
		}
		out.WriteByte(ch)
	}
	return trailingCommaPattern.ReplaceAllString(out.String(), "$1")
}
