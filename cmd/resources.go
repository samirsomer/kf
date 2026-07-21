package cmd

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// EnvVar is a single container environment variable.
type EnvVar struct {
	Name  string
	Value string
}

// ResourceData holds all the values available to templates.
type ResourceData struct {
	Name       string
	Namespace  string
	Image      string
	Replicas   int
	Port       int
	TargetPort int

	// ExtraLabels are merged into metadata.labels (and pod template labels)
	// alongside the default `app: <name>` label. Kept separate from the
	// selector so changing them never breaks Deployment/StatefulSet
	// selector immutability.
	ExtraLabels map[string]string

	// EnvVars are injected as plain container env entries.
	EnvVars []EnvVar

	// ConfigMapName/ConfigMapMode/ConfigMapMountPath wire an existing
	// ConfigMap into the container, either as bulk env vars ("env" mode)
	// or as a mounted volume ("volume" mode).
	ConfigMapName      string
	ConfigMapMode      string
	ConfigMapMountPath string

	// LivenessPath/ReadinessPath, when set, add HTTP-based probes on Port.
	LivenessPath  string
	ReadinessPath string
}

// dns1123LabelRE matches a valid Kubernetes name/label component:
// lowercase alphanumeric, '-' allowed in the middle, max 63 chars.
var dns1123LabelRE = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

// ValidateK8sName checks a string against Kubernetes' DNS-1123 label rules
// (used for resource names, namespaces, and label keys/values) so obviously
// broken manifests are caught before a file is ever written.
func ValidateK8sName(field, value string) error {
	if value == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if len(value) > 63 {
		return fmt.Errorf("%s %q is too long (max 63 characters)", field, value)
	}
	if !dns1123LabelRE.MatchString(value) {
		return fmt.Errorf(
			"%s %q is invalid: must consist of lowercase alphanumeric characters or '-', "+
				"and must start and end with an alphanumeric character (e.g. \"my-app-1\")",
			field, value,
		)
	}
	return nil
}

// resourceDef describes one supported Kubernetes resource type.
type resourceDef struct {
	canonical    string // canonical resource name, also the .tmpl file prefix
	templateFile string
}

// resources maps every accepted alias -> canonical resource definition.
var resources = map[string]resourceDef{}

var canonicalOrder = []string{
	"deployment", "service", "configmap", "secret",
	"ingress", "job", "cronjob", "namespace", "pod", "statefulset",
}

func init() {
	aliases := map[string][]string{
		"deployment":  {"deploy", "deployment", "deployments", "dep"},
		"service":     {"svc", "service", "services"},
		"configmap":   {"cm", "configmap", "configmaps"},
		"secret":      {"secret", "secrets"},
		"ingress":     {"ing", "ingress", "ingresses"},
		"job":         {"job", "jobs"},
		"cronjob":     {"cj", "cronjob", "cronjobs"},
		"namespace":   {"ns", "namespace", "namespaces"},
		"pod":         {"po", "pod", "pods"},
		"statefulset": {"sts", "statefulset", "statefulsets"},
	}

	for canonical, names := range aliases {
		for _, n := range names {
			resources[n] = resourceDef{
				canonical:    canonical,
				templateFile: canonical + ".yaml.tmpl",
			}
		}
	}
}

// lookupResource resolves a user-supplied resource string (possibly a typo
// via a simple aliasing/normalization pass) to a resourceDef.
func lookupResource(raw string) (resourceDef, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if def, ok := resources[key]; ok {
		return def, nil
	}
	return resourceDef{}, fmt.Errorf("unknown resource type %q\n\nSupported types:\n%s", raw, supportedTypesList())
}

func supportedTypesList() string {
	names := make([]string, len(canonicalOrder))
	copy(names, canonicalOrder)
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "  - %s\n", n)
	}
	return b.String()
}
