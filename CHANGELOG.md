# Changelog

## Unreleased

- fix: the run log and the attached k6 log no longer show the values of the variables in the "Environment variables" parameter whose name looks like a secret (it contains key, token, secret, pass, pwd, credential, auth, cookie, session, bearer, jwt or dsn), the passwords in URL values, or the k6 Cloud API token when the script prints them, e.g. in a URL or a header. Other variables are settings and stay readable

## v1.4.9

### Dependency updates

- Go 1.26.0 → 1.27.0
- github.com/emicklei/go-restful/v3 v3.13.0 (removed)
- github.com/fxamacker/cbor/v2 v2.9.2 → v2.9.4
- github.com/go-openapi/jsonpointer v1.0.1 → v1.0.2
- github.com/go-openapi/jsonreference v1.0.1 → v1.0.2
- github.com/go-openapi/swag/* v0.29.2 (removed) (8 modules)
- github.com/json-iterator/go v1.1.12 (removed)
- github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd (removed)
- github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee (removed)
- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19
- golang.org/x/oauth2 v0.36.0 → v0.37.0
- golang.org/x/time v0.15.0 → v0.16.0
- k8s.io/api v0.37.4 → v0.38.0
- k8s.io/apimachinery v0.37.4 → v0.38.0
- k8s.io/client-go v0.37.4 → v0.38.0
- k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad → v0.0.0-20261014044854-ca3452a79603
- k8s.io/streaming v0.37.4 → v0.38.0
- sigs.k8s.io/structured-merge-diff/v6 v6.4.2 (removed)
- sigs.k8s.io/structured-merge-diff/v7 v7.0.1 (added)

## v1.4.8

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.3 → v0.37.4
- k8s.io/apimachinery v0.37.3 → v0.37.4
- k8s.io/client-go v0.37.3 → v0.37.4
- k8s.io/streaming v0.37.3 → v0.37.4

## v1.4.7

- fix: hints and error details state the fact or the next step directly, without "please"
- fix: the run error title says "failed with exit code", like the run log
- fix: wording of the k6 Cloud action description
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)
- fix: scripts using the Loki extension (xk6-loki) work again with the bundled k6
- chore: the bundled k6 no longer includes the xk6-disruptor, xk6-kafka, xk6-msgpack and xk6-subcommand-httpbin extensions: they only support k6 v1 and have not been loaded since v1.3.0, so scripts importing them already failed

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0
- k6 v2.3.0 → v2.4.0

## v1.4.6

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump k8s.io/client-go from 0.37.2 to 0.37.3
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: add GHSA-vf52-ppm4-c35w to trivyignore
- chore: log the cloud stop error when the local stop fails too
- chore: make a repeated k6 stop a no-op for the local process
- chore: remove invalid artifacthub.io/images annotation
- chore: stop passing the unused token to ghcr-cleanup (#239)
- ci: CLA check with a GitHub App token (#231)
- ci: restart test environments without the deployer token (#237)
- ci: stop passing unused secrets to the shared workflow (#236)
- fix: --env values are masked in the logged command; the cloud run status check is authenticated; the local k6 process is always stopped
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.4.5

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_api/v2
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump k8s.io/client-go from 0.37.1 to 0.37.2

## v1.4.4

- chore(deps): bump golang.org/x/net to v0.62.0

## v1.4.3

- chore(deps): force patched klauspost/compress, brotli, avro and x/net in the bundled k6

## v1.4.2

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/extension-kit

## v1.4.1

- build(docker): build with golang:1.27-alpine to pick up Go patch releases

## v1.4.0

- Breaking change: k6 no longer inherits the extension's environment, so scripts can't read secrets like `STEADYBIT_EXTENSION_CLOUD_API_TOKEN` via `__ENV`. Only `K6_*`, proxy, TLS, Kubernetes and basic system variables are passed (#221)
- feat: pass additional environment variables to k6 via `STEADYBIT_EXTENSION_K6_ENV_ALLOW_LIST` (Helm value `k6.envAllowList`) (#222)
- feat: support k6 archives (.tar) for scripts with multiple files (#215)
- feat: optional Duration and Virtual users parameters, passed to k6 as `K6_DURATION` / `K6_VUS`; the experiment editor shows the step with its duration (#220)
- feat: the k6 steps fail right at the start when Duration or Virtual users is set for a script that defines k6 scenarios (#220)
- chore(deps): bump goreleaser/goreleaser from v2.18.2 to v2.18.3

## v1.3.9

- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): force golang.org/x/net v0.61.0 in the bundled k6 binary
- chore(deps): pin xk6-client-prometheus-remote to v0.5.3
- chore(deps): update go toolchain to 1.27.2

## v1.3.8

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump k8s.io/client-go from 0.37.0 to 0.37.1

## v1.3.7

- chore(deps): bump goreleaser/goreleaser from v2.18.1 to v2.18.2
- chore(deps): update bundled k6 to v2.3.0 (#212)

## v1.3.6

- Add OpenTelemetry tracing support
- Update dependencies

## v1.3.5

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- chore(deps): bump goreleaser/goreleaser from v2.17.1 to v2.18.1
- chore: remove fixed CVEs from ignore list

## v1.3.4

- chore(deps): update bundled k6 to v2.2.0 and revisit xk6 pins

## v1.3.3

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine
- chore(deps): bump k8s.io/client-go from 0.36.3 to 0.36.4
- chore: zip artifacts in-process, drop the zip package dependency (#200)
- test(e2e): assert the run's output files come back as artifacts

## v1.3.2

- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#198)
- chore(deps): pin goreleaser build toolchain to go1.26.6
- chore(deps): use go-version-file, drop patch pin (go 1.26) (#197)

## v1.3.1

- chore(deps): bump github.com/jarcoal/httpmock from 1.4.1 to 1.4.2
- chore(deps): bump goreleaser/goreleaser from v2.17.0 to v2.17.1
- feat: support filtering targets out of discovery

## v1.3.0

- chore(deps): update dependencies
- feat: update bundled k6 to v2.1.0 (#194)
- fix: force grpc 1.82.1 in k6 binary to resolve GHSA-hrxh-6v49-42gf

## v1.3.0

- feat: update bundled k6 to v2.1.0
- fix: adapt to k6 v2 cloud CLI change (`k6 cloud run` instead of `k6 cloud`)

## v1.2.9

- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v1.2.8

- chore(deps): bump go to 1.26.5 (#192)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#193)

## v1.2.7

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump goreleaser/goreleaser from v2.16.0 to v2.17.0
- chore: add Claude Code workflows (#185)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: avoid panic and token disclosure when starting a K6 cloud run
- fix: don't panic when starting a K6 cloud run with an API token shorter than 5 characters, and stop logging the last characters of the cloud API token
- fix: resolve data race on the process exit code (#187)
- fix: resolve the data race on the K6 process exit code between the process-reaping goroutine and the status/stop handlers (via `extcmd.CmdState.Wait`/`ExitCode`)

## v1.2.6

- chore(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#179)
- chore(deps): bump k8s.io/client-go from 0.36.1 to 0.36.2

## v1.2.5

- chore(deps): bump goreleaser/goreleaser from v2.15.4 to v2.16.0
- chore: update to go 1.26.4
- chore: update to k6 v1.8.0 (#177)
- feat: add weekly auto patch-release workflow

## (next)

- Update to k6 v1.8.0

## v1.2.4

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.2.3

- Bump Go to 1.26.3
- Update dependencies

## v1.2.2

- Bump Go to 1.26.2
- Update dependencies

## v1.2.1

- Bump Go to 1.25.9
- Update to k6 v1.7.1
- Log k6 exit code on warn
- Update dependencies

## v1.2.0

- Add same k6 extensions as supported on k6 cloud
- Support if-none-match for the extension list endpoint

## v1.1.6

- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.1.5

- Update dependencies (k6 v1.6.1)

## v1.1.4

- Update dependencies

## v1.1.3

- Update dependencies (k6 v1.5.0)

## v1.1.2

- Update dependencies

## v1.1.1

- Update dependencies

## v1.1.0

- Update K6 from v0.57.0 to v1.4.1

## v1.0.23

- Updated dependencies

## v1.0.22

- Updated dependencies
- Update K6 to v0.57.0
- Fixed ARM image

## v1.0.21

- Updated dependencies
- Environment Variables are optional

## v1.0.20

- Update dependencies
- Update K6 to v0.55.1

## v1.0.19

- Optional location selection (can be enabled via STEADYBIT_EXTENSION_ENABLE_LOCATION_SELECTION env var, requires platform => 2.1.27)
- Use uid instead of name for user statement in Dockerfile

## v1.0.18

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.0.17

- Update dependencies (go 1.22)
- Update K6 to v0.51.0

## v1.0.16

- Update K6 to v0.50.0

## v1.0.15

- Broken release

## v1.0.14

- Broken release

## v1.0.13

- Update dependencies

## v1.0.12

- Update dependencies

## v1.0.11

- Update dependencies

## v1.0.10

- Update dependencies

## v1.0.9

- Update dependencies

## v1.0.8

- Added `pprof` endpoints for debugging purposes
- Update dependencies

## v1.0.6

- update dependencies
- added https_proxy support documentation

## v1.0.5

- migration to new unified steadybit actionIds and targetTypes

## v1.0.4

- update dependencies

## v1.0.3

- update dependencies

## v1.0.2

 - add linux package build

## v1.0.2

 - zip log files and metrics if > 1 MB

## v1.0.1

 - K6 Cloud: Stop running load tests per API if the user stops the steadybit experiment

## v1.0.0

 - Initial release
