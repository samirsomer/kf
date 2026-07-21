package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const defaultConfigFile = "kf.yaml"

// loadConfigDefaults reads a small flat "key: value" config file and returns
// it as a map of flag-name -> default-value strings. It intentionally does
// NOT depend on a full YAML library (kf ships with zero external
// dependencies) — it supports exactly what kf's own flags need:
//
//	image: myregistry.io/team/app
//	namespace: staging
//	replicas: 3
//	port: 8080
//	target-port: 8080
//	labels: team=platform,env=staging
//	env: LOG_LEVEL=info,FEATURE_X=true
//	configmap: app-config
//	configmap-mode: env
//	configmap-mount-path: /etc/config
//	liveness-path: /healthz
//	readiness-path: /ready
//
// Blank lines and lines starting with '#' are ignored. Missing file is not
// an error — it just means "no config-provided defaults".
func loadConfigDefaults(path string) (map[string]string, error) {
	defaults := map[string]string{}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaults, nil
		}
		return nil, fmt.Errorf("could not read config file %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("%s:%d: expected \"key: value\", got %q", path, lineNo, line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		defaults[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read config file %s: %w", path, err)
	}
	return defaults, nil
}

// preScanFlag does a lightweight manual scan for a flag's value before the
// real flag.FlagSet is constructed — needed because we must know
// --config's value in order to load defaults for the *other* flags.
func preScanFlag(args []string, name string) string {
	prefix1 := "--" + name + "="
	prefix2 := "--" + name
	for i, a := range args {
		if strings.HasPrefix(a, prefix1) {
			return strings.TrimPrefix(a, prefix1)
		}
		if a == prefix2 && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
