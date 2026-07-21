package cmd

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"kf/templates"
)

// templateFuncs are available inside every .yaml.tmpl file.
var templateFuncs = template.FuncMap{
	// quote produces a YAML-safe double-quoted scalar so user-supplied
	// values (env values, label values, mount paths...) can never break
	// the surrounding YAML structure.
	"quote": func(s string) string { return strconv.Quote(s) },
	// labelKeys returns a map's keys sorted, so generated YAML is
	// deterministic across runs (Go's template `range` over a map is
	// already sorted, but we keep this explicit and reusable).
	"labelKeys": func(m map[string]string) []string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return keys
	},
}

// buildFlags is everything the `create` command (and `create bundle`)
// accepts. Centralized so bundle mode can reuse the exact same parsing.
type buildFlags struct {
	image              string
	namespace          string
	replicas           int
	port               int
	targetPort         int
	labelsRaw          string
	envVars            []EnvVar
	configMapName      string
	configMapMode      string
	configMapMountPath string
	livenessPath       string
	readinessPath      string
	output             string
	outputDir          string
	stdout             bool
	force              bool
	validate           bool
	with               string // bundle-only: comma list of extra resources
	config             string
}

func registerBuildFlags(fs *flag.FlagSet, defaults map[string]string, bf *buildFlags) {
	get := func(key, fallback string) string {
		if v, ok := defaults[key]; ok && v != "" {
			return v
		}
		return fallback
	}
	getInt := func(key string, fallback int) int {
		if v, ok := defaults[key]; ok && v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return fallback
	}

	fs.StringVar(&bf.image, "image", get("image", "nginx:latest"), "container image to use")
	fs.StringVar(&bf.namespace, "namespace", get("namespace", "default"), "kubernetes namespace")
	fs.IntVar(&bf.replicas, "replicas", getInt("replicas", 1), "number of replicas (deployment/statefulset)")
	fs.IntVar(&bf.port, "port", getInt("port", 80), "container/service port")
	fs.IntVar(&bf.targetPort, "target-port", getInt("target-port", 0), "service target port (defaults to --port)")
	fs.StringVar(&bf.labelsRaw, "labels", get("labels", ""), "extra labels, e.g. team=platform,env=staging")
	fs.Var(&envVarList{vars: &bf.envVars}, "env", "container env var KEY=value (repeatable); also seeds `kf create configmap`")
	fs.StringVar(&bf.configMapName, "from-configmap", get("configmap", ""), "name of an existing ConfigMap to wire into the container")
	fs.StringVar(&bf.configMapMode, "configmap-mode", get("configmap-mode", "env"), "how to wire --from-configmap in: \"env\" or \"volume\"")
	fs.StringVar(&bf.configMapMountPath, "configmap-mount-path", get("configmap-mount-path", "/etc/config"), "mount path when --configmap-mode=volume")
	fs.StringVar(&bf.livenessPath, "liveness-path", get("liveness-path", ""), "HTTP path for a livenessProbe on --port (e.g. /healthz)")
	fs.StringVar(&bf.readinessPath, "readiness-path", get("readiness-path", ""), "HTTP path for a readinessProbe on --port (e.g. /ready)")
	fs.StringVar(&bf.output, "output", "", "output file path (single-resource only; default: <name>-<resource>.yaml)")
	fs.StringVar(&bf.outputDir, "output-dir", ".", "directory to write file(s) into")
	fs.BoolVar(&bf.stdout, "stdout", false, "print manifest to stdout instead of writing a file")
	fs.BoolVar(&bf.force, "force", false, "overwrite output file(s) if they already exist")
	fs.BoolVar(&bf.validate, "validate", true, "run `kubectl apply --dry-run=client` against the generated file if kubectl is on PATH")
	fs.StringVar(&bf.with, "with", "service", "bundle-only: comma list of extra resources, e.g. service,configmap,ingress")
	fs.StringVar(&bf.config, "config", defaultConfigFile, "path to a kf config file providing flag defaults")
}

// Create implements `kf create <resource> <name> [flags]` and
// `kf create bundle <name> [--with=...] [flags]`.
func Create(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: kf create <resource> <name> [flags]\n       kf create bundle <name> [--with=service,configmap] [flags]\n\nSupported types:\n%s", supportedTypesList())
	}

	resourceArg, name := args[0], args[1]
	rest := args[2:]

	configPath := preScanFlag(rest, "config")
	if configPath == "" {
		configPath = defaultConfigFile
	}
	defaults, err := loadConfigDefaults(configPath)
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	bf := &buildFlags{}
	registerBuildFlags(fs, defaults, bf)
	if err := fs.Parse(rest); err != nil {
		return err
	}

	if bf.targetPort == 0 {
		bf.targetPort = bf.port
	}
	if err := ValidateK8sName("name", name); err != nil {
		return err
	}
	if err := ValidateK8sName("namespace", bf.namespace); err != nil {
		return err
	}
	labels, err := parseLabels(bf.labelsRaw)
	if err != nil {
		return err
	}
	if bf.configMapMode != "env" && bf.configMapMode != "volume" {
		return fmt.Errorf("--configmap-mode must be \"env\" or \"volume\", got %q", bf.configMapMode)
	}

	if strings.EqualFold(resourceArg, "bundle") {
		return createBundle(name, bf, labels)
	}

	def, err := lookupResource(resourceArg)
	if err != nil {
		return err
	}
	if bf.output != "" && bf.stdout {
		return fmt.Errorf("--output and --stdout are mutually exclusive")
	}

	data := resourceDataFor(name, def.canonical, bf, labels)
	return renderAndWrite(def, data, bf)
}

// resourceDataFor assembles the ResourceData a template needs. ConfigMap
// wiring and probes only make sense on resources that actually run
// containers; harmless to leave populated for others since templates for
// those resources simply don't reference the fields.
func resourceDataFor(name, canonical string, bf *buildFlags, labels map[string]string) ResourceData {
	data := ResourceData{
		Name:               name,
		Namespace:          bf.namespace,
		Image:              bf.image,
		Replicas:           bf.replicas,
		Port:               bf.port,
		TargetPort:         bf.targetPort,
		ExtraLabels:        labels,
		EnvVars:            bf.envVars,
		ConfigMapName:      bf.configMapName,
		ConfigMapMode:      bf.configMapMode,
		ConfigMapMountPath: bf.configMapMountPath,
		LivenessPath:       bf.livenessPath,
		ReadinessPath:      bf.readinessPath,
	}
	if data.ConfigMapName == "" {
		data.ConfigMapMode = "" // suppress envFrom/volume blocks entirely
	}
	// A freshly created configmap doesn't wire itself into itself.
	if canonical == "configmap" || canonical == "secret" || canonical == "namespace" || canonical == "service" || canonical == "ingress" {
		data.ConfigMapMode = ""
	}
	return data
}

// renderAndWrite renders one resource's template and either prints it or
// writes it to disk, then (best-effort) validates it via kubectl.
func renderAndWrite(def resourceDef, data ResourceData, bf *buildFlags) error {
	tmplBytes, err := templates.FS.ReadFile(def.templateFile)
	if err != nil {
		return fmt.Errorf("internal error: could not load template %s: %w", def.templateFile, err)
	}
	tmpl, err := template.New(def.templateFile).Funcs(templateFuncs).Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("internal error: could not parse template: %w", err)
	}

	if bf.stdout {
		return tmpl.Execute(os.Stdout, data)
	}

	outPath := bf.output
	if outPath == "" {
		outPath = filepath.Join(bf.outputDir, data.Name+"-"+def.canonical+".yaml")
	}

	if _, err := os.Stat(outPath); err == nil && !bf.force {
		return fmt.Errorf("%s already exists (use --force to overwrite, or --output to choose a different path)", outPath)
	}
	if dir := filepath.Dir(outPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("could not create directory %s: %w", dir, err)
		}
	}

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("could not create file %s: %w", outPath, err)
	}
	if err := tmpl.Execute(f, data); err != nil {
		f.Close()
		return fmt.Errorf("could not render template: %w", err)
	}
	f.Close()

	fmt.Printf("✓ created %s (%s)\n", outPath, def.canonical)

	if bf.validate {
		validateWithKubectl(outPath)
	}
	return nil
}

// createBundle generates a Deployment plus whatever's listed in --with
// (default: just a Service), all sharing the same name/labels/env/etc.
func createBundle(name string, bf *buildFlags, labels map[string]string) error {
	if bf.output != "" {
		return fmt.Errorf("--output isn't supported with bundle (multiple files are written) — use --output-dir instead")
	}
	if bf.stdout {
		return fmt.Errorf("--stdout isn't supported with bundle — create individual resources instead")
	}

	extras := []string{}
	for _, w := range strings.Split(bf.with, ",") {
		w = strings.TrimSpace(w)
		if w != "" {
			extras = append(extras, w)
		}
	}

	resourceArgs := append([]string{"deployment"}, extras...)
	seen := map[string]bool{}
	for _, r := range resourceArgs {
		def, err := lookupResource(r)
		if err != nil {
			return fmt.Errorf("in --with: %w", err)
		}
		if seen[def.canonical] {
			continue
		}
		seen[def.canonical] = true

		data := resourceDataFor(name, def.canonical, bf, labels)
		if err := renderAndWrite(def, data, bf); err != nil {
			return fmt.Errorf("generating %s: %w", def.canonical, err)
		}
	}
	return nil
}

// validateWithKubectl is a best-effort sanity check: if kubectl is
// available on PATH, run a client-side dry-run apply so obvious structural
// mistakes surface immediately. If kubectl isn't installed, this is a
// silent no-op — kf never requires a cluster or kubectl to function.
func validateWithKubectl(path string) {
	kubectlPath, err := exec.LookPath("kubectl")
	if err != nil {
		return
	}
	cmd := exec.Command(kubectlPath, "apply", "--dry-run=client", "--validate=false", "-f", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("  ⚠ kubectl dry-run reported an issue:\n%s\n", indentLines(string(out)))
		return
	}
	fmt.Println("  ✓ kubectl dry-run validation passed")
}

func indentLines(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = "    " + l
	}
	return strings.Join(lines, "\n")
}
