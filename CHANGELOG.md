# Changelog

All notable changes to this project are documented here.
Format loosely follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
versions follow [SemVer](https://semver.org/).

## [Unreleased]

## [0.2.0]
### Added
- `--labels`, `--env` (repeatable), `--from-configmap` / `--configmap-mode`,
  `--liveness-path` / `--readiness-path`
- `kf create bundle <name> --with=...` for generating related resources in one call
- `kf.yaml` config file support for project-wide flag defaults
- Kubernetes DNS-1123 name/label validation before writing any file
- Best-effort `kubectl apply --dry-run=client` validation when `kubectl` is on PATH
### Changed
- Default output filename is now `<name>-<resource>.yaml` (previously `<resource>.yaml`),
  so generating multiple resources of the same kind no longer collides

## [0.1.0]
### Added
- Initial release: `kf create <resource> <name>` for deployment, service,
  configmap, secret, ingress, job, cronjob, namespace, pod, statefulset
- `kf list`, `kf version`, `kf help`
