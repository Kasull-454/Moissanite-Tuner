package main

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// The configuration keeps yafti's format (yafti.yml): screens, each with
// its actions. An action with only a script runs it in a terminal; one
// with options or a status script opens a dialog that checks the status,
// then offers the options, the one matching the status marked.

type config struct {
	Screens []screen `yaml:"screens"`
}

type screen struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	// Icon is the drawer's icon, a name of the icon theme; an extension of
	// Moissanite Tuner, which yafti ignores.
	Icon    string    `yaml:"icon"`
	Actions []*action `yaml:"actions"`
}

type action struct {
	ID           string   `yaml:"id"`
	Title        string   `yaml:"title"`
	Description  string   `yaml:"description"`
	Script       string   `yaml:"script"`
	StatusScript string   `yaml:"status_script"`
	Options      []option `yaml:"options"`
}

type option struct {
	ID     string `yaml:"id"`
	Label  string `yaml:"label"`
	Script string `yaml:"script"`
}

// managed tells that the action opens a dialog instead of a terminal.
func (a *action) managed() bool { return len(a.Options) > 0 || a.StatusScript != "" }

func loadConfig(path string) (*config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// matches tells whether the action answers a search, by its title or its
// description.
func (a *action) matches(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" || strings.Contains(strings.ToLower(a.Title), q) || strings.Contains(strings.ToLower(a.Description), q)
}
