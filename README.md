# kf - Kubernetes manifest scaffolder

`kf` is a small, dependency-free Go CLI that generates ready-to-edit
Kubernetes YAML manifests, so you stop hand-writing (or copy-pasting)
boilerplate `Deployment`/`Service`/`Ingress` files.

```bash
kf create deployment test
# -> writes ./test-deployment.yaml
```

It ships as a **single static binary** no Python, no Jinja, no Helm chart
to maintain, no cluster or `kubectl` required to run it.

## Contents

- [Why this exists](#why-this-exists)
- [Install / build](#install--build)
- [Quick start](#quick-start)
- [Commands](#commands)
- [Supported resource types](#supported-resource-types)
- [Flags](#flags)
- [Config file (`kf.yaml`)](#config-file-kfyaml)
- [Bundles](#bundles)
- [Wiring in a ConfigMap](#wiring-in-a-configmap)
- [Health probes](#health-probes)
- [Validation](#validation)
- [More examples](#more-examples)
- [Project layout](#project-layout)
- [Releases & CI](#releases--ci)
- [Extending it](#extending-it)
- [Limitations / FAQ](#limitations--faq)

## Why this exists

Writing Kubernetes YAML by hand is repetitive and error-prone, it's easy to
forget resource limits, mistype a selector label so it no longer matches the
pod template, or leave a namespace off. `kf` takes the handful of values
that actually change between manifests (name, image, port, replicas...) and
fills in the rest with a sane, consistent structure.

It sits between two extremes:
- **`kubectl create ... --dry-run=client -o yaml`**  built-in, zero
  install, but can't generate every resource type (no StatefulSets, for
  example) and doesn't remember your defaults between invocations.
- **Helm / Kustomize**  powerful, but a templating framework and chart
  structure is often more than a small service or one-off job needs.

`kf` covers that middle ground: one binary, one command, a real file on
disk that's yours to edit afterward.

## Install / build

**From a release** (no Go required)  grab the binary for your OS/arch from
the repo's [Releases page](#releases--ci) and put it on your `PATH`.

**From source**  requires Go 1.22+. There are no external module
dependencies, so it builds fully offline:

```bash
go build -o kf .
sudo mv kf /usr/local/bin/kf   # optional: put it on your PATH
```

## Quick start

```bash
kf create deployment test               # -> test-deployment.yaml
kf create service test --port 8080      # -> test-service.yaml
kf list                                 # see every supported resource type
kf version
kf help                                 # full flag reference, same as below
```

## Commands

```
kf create <resource> <name> [flags]
kf create bundle <name> [--with=service,configmap,...] [flags]
kf list
kf version
kf help
```

`kf create <resource> <name>` renders one manifest and writes it to
`<name>-<resource>.yaml` in the current directory (configurable - see
[Flags](#flags)). Every field you don't override falls back to a sensible
default (see the flags table), so the shortest possible invocation 
`kf create deployment test`  always produces a valid, complete manifest.

## Supported resource types

| Resource      | Aliases      |
|---------------|--------------|
| `deployment`  | `deploy`, `dep` |
| `service`     | `svc`        |
| `configmap`   | `cm`         |
| `secret`      | —            |
| `ingress`     | `ing`        |
| `job`         | —            |
| `cronjob`     | `cj`         |
| `namespace`   | `ns`         |
| `pod`         | `po`         |
| `statefulset` | `sts`        |

Any alias works anywhere a resource name is expected: `kf create deploy`,
`kf create dep`, and `kf create deployment` are identical.

`bundle` (see [Bundles](#bundles) below) is a separate pseudo-resource  it
isn't in this list because it generates *multiple* files, not one.

## Flags

These apply to `kf create <resource> <name>` and `kf create bundle <name>`
alike.

| Flag                     | Default                   | Description |
|--------------------------|----------------------------|-------------|
| `--image`                | `nginx:latest`             | container image |
| `--namespace`            | `default`                  | Kubernetes namespace |
| `--replicas`             | `1`                        | replica count (deployment/statefulset) |
| `--port`                 | `80`                       | container/service port |
| `--target-port`          | value of `--port`          | service target port |
| `--labels`               | *(none)*                   | extra labels, e.g. `team=platform,env=staging` |
| `--env KEY=value`        | *(none)*                   | container env var; **repeatable**; also seeds `kf create configmap` |
| `--from-configmap`       | *(none)*                   | name of an existing ConfigMap to wire into the container |
| `--configmap-mode`       | `env`                      | `env` (bulk `envFrom`) or `volume` (mounted file) |
| `--configmap-mount-path` | `/etc/config`               | mount path, only used when `--configmap-mode=volume` |
| `--liveness-path`        | *(none)*                    | adds an HTTP `livenessProbe` on `--port` |
| `--readiness-path`       | *(none)*                    | adds an HTTP `readinessProbe` on `--port` |
| `--output`                | `<name>-<resource>.yaml`    | exact output file path (single-resource `create` only, not `bundle`) |
| `--output-dir`             | `.`                          | directory to write file(s) into |
| `--stdout`                  | `false`                       | print the manifest instead of writing a file |
| `--force`                    | `false`                        | overwrite the output file(s) if they already exist |
| `--validate`                  | `true`                           | best-effort `kubectl apply --dry-run=client` check see [Validation](#validation) |
| `--with`                       | `service`                         | **`bundle` only** comma list of extra resources, e.g. `service,configmap,ingress` |
| `--config`                      | `kf.yaml`                          | path to a [config file](#config-file-kfyaml) providing defaults for any flag above |

Every flag has a `-name value` and `-name=value` form (standard Go `flag`
package behavior). Run `kf help` any time for this same table in-terminal.

**Validation on names:** the resource `<name>` and `--namespace` are checked
against Kubernetes' DNS-1123 naming rules (lowercase alphanumeric and `-`,
must start/end alphanumeric) before anything is written. `--labels` keys and
values go through the same check. This catches things like
`kf create deploy My_App` immediately instead of writing a file `kubectl`
would later reject.

## Config file (`kf.yaml`)

Drop a `kf.yaml` in your project root to set defaults once instead of
repeating flags on every invocation. Command-line flags always take
priority over the config file.

```yaml
# kf.yaml
image: myregistry.io/team/app
namespace: staging
labels: team=platform,env=staging
liveness-path: /healthz
readiness-path: /ready
port: 9090
```

```bash
kf create deploy worker
# picks up image/namespace/labels/probes/port from kf.yaml above

kf create deploy worker --port 3000
# --port on the command line still wins over kf.yaml
```

Use `--config path/to/file.yaml` to point at a different file (e.g. one
config per environment: `kf create deploy api --config prod.yaml`).

This is intentionally a **small flat parser**, not a full YAML
implementation `kf` has zero external dependencies, so it only
understands simple `key: value` lines (comments with `#` and blank lines
are fine). It supports exactly the flag names listed in the table above,
using the same names (e.g. `target-port`, not `targetPort`).

## Bundles

Most services need more than just a Deployment. `kf create bundle` renders
several related resources in one call, all sharing the same name, labels,
image, env vars, and so on:

```bash
kf create bundle myapp --with=service,configmap,ingress \
  --image myrepo/myapp:2.0 --port 3000
```

```
✓ created myapp-deployment.yaml (deployment)
✓ created myapp-service.yaml (service)
✓ created myapp-configmap.yaml (configmap)
✓ created myapp-ingress.yaml (ingress)
```

A Deployment is always included; `--with` (default: `service`) adds
whatever else you list, using the same resource names/aliases as `create`.
`--output` isn't available in bundle mode since it writes multiple files 
use `--output-dir` to choose where they land, and `--force` to overwrite.

## Wiring in a ConfigMap

`--from-configmap <name>` references a ConfigMap that already exists (or
that you generate separately with `kf create configmap`) and wires it into
the container two ways:

```bash
# bulk env vars from the whole ConfigMap
kf create deploy api --from-configmap api-config

# mounted as a file instead
kf create deploy api --from-configmap api-config \
  --configmap-mode volume --configmap-mount-path /etc/app
```

To generate the ConfigMap's own contents, reuse `--env`:

```bash
kf create configmap api-config --env LOG_LEVEL=info --env FEATURE_X=true
```

## Health probes

```bash
kf create deploy api --liveness-path /healthz --readiness-path /ready
```

Adds standard HTTP `livenessProbe`/`readinessProbe` blocks against
`--port`, with a 5s initial delay and 10s period - a reasonable starting
point, meant to be tuned afterward.

## Validation

If `kubectl` is available on your `PATH`, every generated file is checked
with `kubectl apply --dry-run=client --validate=false -f <file>`
immediately after writing, surfacing obvious structural problems right
away. If `kubectl` isn't installed, this is a **silent no-op**  `kf` never
requires a cluster, kubeconfig, or `kubectl` to function. Disable it
explicitly with `--validate=false` if you'd rather not shell out at all.

## More examples

```bash
kf create deployment test
kf create deploy api --image myrepo/api:1.4.0 --replicas 3 --port 8080
kf create deploy api --labels team=platform,env=staging --env LOG_LEVEL=info
kf create service test --port 80 --target-port 8080
kf create ns staging
kf create cm app-config --stdout              # print instead of writing
kf create deploy api --output custom-name.yaml
kf create deploy api --output-dir manifests/
kf create sts db --replicas 3 --port 5432
```

## Project layout

```
kf/
├── main.go                     # entrypoint, subcommand dispatch
├── go.mod
├── Makefile                    # build / vet / test / release (local cross-compile)
├── .goreleaser.yaml            # release config used by the GitHub Actions release workflow
├── .gitignore
├── LICENSE
├── CHANGELOG.md
├── README.md
├── .github/
│   └── workflows/
│       ├── ci.yml              # build + vet + test + cross-compile check on every push/PR
│       └── release.yml         # builds & publishes binaries via GoReleaser on tag push
├── cmd/
│   ├── root.go                 # kf list / kf help / kf version text
│   ├── create.go               # `create` + `create bundle`, flag wiring, rendering
│   ├── resources.go            # resource/alias registry, ResourceData, name validation
│   ├── flags.go                # --env / --labels custom flag parsing
│   └── config.go                # kf.yaml loader
└── templates/
    ├── embed.go                 # go:embed directive bundling *.yaml.tmpl into the binary
    ├── deployment.yaml.tmpl
    ├── service.yaml.tmpl
    ├── configmap.yaml.tmpl
    ├── secret.yaml.tmpl
    ├── ingress.yaml.tmpl
    ├── job.yaml.tmpl
    ├── cronjob.yaml.tmpl
    ├── namespace.yaml.tmpl
    ├── pod.yaml.tmpl
    └── statefulset.yaml.tmpl
```

## Releases & CI

`kf` is pure Go standard library no cgo, no OS-specific code so it
cross-compiles cleanly to Linux, macOS (Intel + Apple Silicon), and Windows
from any machine with Go installed. This repo is set up to build and
publish those binaries automatically.

**Setting it up on a fresh GitHub repo:**

```bash
git init
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/<you>/kf.git
git push -u origin main
```

Edit `.goreleaser.yaml` and set `release.github.owner`/`name` to your repo
(and update `LICENSE`'s copyright line). No other setup is required 
`GITHUB_TOKEN` in the release workflow is provided automatically by GitHub
Actions, nothing to configure in repo secrets.

**Day to day (`ci.yml`):** every push and PR to `main` runs `go vet`,
`go build`, `go test`, and a cross-compile check for all five release
targets — catches build breakage before it reaches a tag.

**Cutting a release (`release.yml`):** tag a commit with a semver tag and
push it:

```bash
git tag v0.3.0
git push origin v0.3.0
```

That triggers GoReleaser, which:
1. Cross-compiles `linux/amd64`, `linux/arm64`, `darwin/amd64`,
   `darwin/arm64`, `windows/amd64`
2. Bakes the tag into `kf version` output via `-ldflags -X`
3. Packages each binary as `.tar.gz` (`.zip` on Windows) alongside the
   `README.md` and `LICENSE`
4. Generates `checksums.txt` and a changelog from commit messages
5. Publishes everything to the repo's **Releases** page

Users then install a specific version without needing Go installed at all:

```bash
curl -L https://github.com/<you>/kf/releases/latest/download/kf_<version>_linux_amd64.tar.gz \
  | tar xz
sudo mv kf /usr/local/bin/
```

**No GitHub Actions available / want to release manually?** `make release`
does the same cross-compilation locally and writes `dist/` with all five
binaries plus `checksums.txt` — upload that directory's contents to a GitHub
Release by hand.

**Versioning:** tags should be semver (`vMAJOR.MINOR.PATCH`). Bump
`CHANGELOG.md` under `[Unreleased]` as you go, then move those notes under
the new version heading when you tag.

## Extending it

Templates are plain Go `text/template` files, embedded into the compiled
binary via `go:embed` so `kf` stays a single self-contained executable
with no runtime file dependencies. Two helper functions are available
inside every template:

- `quote` safely YAML-quotes a string (used for env values, label values,
  anything user-supplied that could otherwise break YAML syntax)
- `labelKeys` returns a label map's keys sorted, for deterministic output

To add a new resource type:

1. Add `templates/<name>.yaml.tmpl`, using fields from the `ResourceData`
   struct in `cmd/resources.go` (`.Name`, `.Namespace`, `.Image`,
   `.EnvVars`, `.ExtraLabels`, etc).
2. Register the resource name (and any aliases) in `cmd/resources.go`'s
   `aliases` map.
3. `go build -o kf .` and try it.

## Limitations / FAQ

**Why isn't the config file real YAML?**
To keep `kf` dependency-free (no `go.sum`, nothing to `go mod download`).
It covers the flat `key: value` shape every current flag needs; nested
YAML isn't supported.

**Does `kf` talk to a cluster?**
No. It only ever reads a config file and writes a local YAML file. The
optional `kubectl` validation step is read-only (`--dry-run=client`) and
skipped entirely if `kubectl` isn't installed.

**Can I generate multiple resources of the same kind without collisions?**
Yes the default filename is `<name>-<resource>.yaml`, so
`kf create deploy api` and `kf create deploy web` never collide. Use
`--output` to pick an exact filename, or `--force` to overwrite on purpose.

**What if a resource type I need isn't supported?**
Open the relevant `.tmpl` file as a starting point, or see
[Extending it](#extending-it) above adding a new resource type is a
two-file change.
