// Package config loads ps5-update configuration from the environment.
package config

import (
	"fmt"
	"regexp"
	"strings"

	common "github.com/openpak/ps5-common/config"
)

// DefaultVersion is the firmware version announced when the console does not report one.
const DefaultVersion = "13.60"

var versionRe = regexp.MustCompile(`^[0-9]{1,3}\.[0-9]{2}(\.[0-9]{2})?$`)

type Config struct {
	*common.Config
	Version string // PS5_UPDATE_VERSION, default 13.60
}

// Load reads the environment through getenv (os.Getenv in production).
func Load(getenv func(string) string) (*Config, error) {
	cc, err := common.Load(getenv)
	if err != nil {
		return nil, err
	}
	v := strings.TrimSpace(getenv("PS5_UPDATE_VERSION"))
	if v == "" {
		v = DefaultVersion
	}
	if !versionRe.MatchString(v) {
		return nil, fmt.Errorf("PS5_UPDATE_VERSION must look like 13.60")
	}
	return &Config{Config: cc, Version: v}, nil
}

// ValidVersion reports whether v is an acceptable version label.
func ValidVersion(v string) bool { return versionRe.MatchString(v) }
