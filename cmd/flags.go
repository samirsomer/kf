package cmd

import (
	"fmt"
	"sort"
	"strings"
)

// envVarList implements flag.Value so `--env KEY=value` can be passed
// multiple times on one command line.
type envVarList struct {
	vars *[]EnvVar
}

func (e *envVarList) String() string {
	if e.vars == nil {
		return ""
	}
	parts := make([]string, 0, len(*e.vars))
	for _, v := range *e.vars {
		parts = append(parts, v.Name+"="+v.Value)
	}
	return strings.Join(parts, ",")
}

func (e *envVarList) Set(raw string) error {
	name, value, ok := strings.Cut(raw, "=")
	if !ok || name == "" {
		return fmt.Errorf("invalid --env value %q, expected KEY=value", raw)
	}
	*e.vars = append(*e.vars, EnvVar{Name: strings.TrimSpace(name), Value: value})
	return nil
}

// parseLabels turns "team=platform,env=staging" into a map, validating each
// key/value against Kubernetes label rules. Empty input returns an empty map.
func parseLabels(raw string) (map[string]string, error) {
	labels := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return labels, nil
	}
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		key, value, ok := strings.Cut(pair, "=")
		if !ok || key == "" {
			return nil, fmt.Errorf("invalid --labels entry %q, expected key=value", pair)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if err := ValidateK8sName("label key", key); err != nil {
			return nil, err
		}
		if value != "" {
			if err := ValidateK8sName(fmt.Sprintf("value for label %q", key), value); err != nil {
				return nil, err
			}
		}
		labels[key] = value
	}
	return labels, nil
}

// sortedLabelKeys returns label map keys sorted, so template output (and
// therefore generated YAML) is deterministic across runs.
func sortedLabelKeys(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
