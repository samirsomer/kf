package cmd

import "fmt"

// version is overridden at build time via:
//   go build -ldflags "-X kf/cmd.version=$(git describe --tags)"
// Falls back to "dev" for plain `go build` / `go run`.
var version = "dev"

// List prints every supported resource type.
func List() {
	fmt.Println("Supported resource types:")
	fmt.Print(supportedTypesList())
	fmt.Println("  - bundle    (pseudo-resource: deployment + --with=... in one shot)")
}

// Usage prints top-level CLI help.
func Usage() {
	fmt.Printf(`kf - generate Kubernetes manifest templates

USAGE:
  kf create <resource> <name> [flags]
  kf create bundle <name> [--with=service,configmap,...] [flags]
  kf list
  kf version

RESOURCES:
%s
FLAGS (for create):
  --image string                container image (default "nginx:latest")
  --namespace string             kubernetes namespace (default "default")
  --replicas int                 replica count for deployment/statefulset (default 1)
  --port int                     container/service port (default 80)
  --target-port int              service target port (defaults to --port)
  --labels string                extra labels, e.g. team=platform,env=staging
  --env KEY=value                container env var (repeatable); also seeds `+"`kf create configmap`"+`
  --from-configmap string        wire an existing ConfigMap into the container
  --configmap-mode string        "env" or "volume" (default "env")
  --configmap-mount-path string  mount path when --configmap-mode=volume (default "/etc/config")
  --liveness-path string         adds a livenessProbe on --port (e.g. /healthz)
  --readiness-path string        adds a readinessProbe on --port (e.g. /ready)
  --output string                exact output file path (single-resource only)
  --output-dir string            directory to write into (default ".")
  --stdout                       print manifest to stdout instead of writing a file
  --force                        overwrite output file(s) if they already exist
  --validate                     run kubectl dry-run validation if kubectl is on PATH (default true)
  --with string                  bundle-only: extra resources, e.g. service,configmap (default "service")
  --config string                path to a kf config file with flag defaults (default "kf.yaml")

Default output filename is now "<name>-<resource>.yaml" (e.g. test-deployment.yaml),
so creating several resources of the same kind never collides.

EXAMPLES:
  kf create deployment test
  kf create deploy api --image myrepo/api:1.4.0 --replicas 3 --port 8080
  kf create deploy api --labels team=platform,env=staging --env LOG_LEVEL=info
  kf create deploy api --liveness-path /healthz --readiness-path /ready
  kf create deploy api --from-configmap api-config --configmap-mode volume
  kf create cm app-config --env FOO=bar --env BAZ=qux
  kf create bundle api --with=service,configmap,ingress
  kf create deploy api --config prod.yaml

CONFIG FILE (kf.yaml in the current directory, or --config path):
  image: myregistry.io/team/app
  namespace: staging
  labels: team=platform,env=staging
  liveness-path: /healthz
  readiness-path: /ready
`, supportedTypesList())
}

// Version prints the CLI version.
func Version() {
	fmt.Println("kf version " + version)
}
