package extk6

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-k6/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extcmd"
	"github.com/steadybit/extension-kit/extconversion"
	"github.com/steadybit/extension-kit/extfile"
	"github.com/steadybit/extension-kit/extmask"
	"github.com/steadybit/extension-kit/extutil"
)

const (
	targetType = "com.steadybit.extension_k6.location"
	targetIcon = "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZmlsbC1ydWxlPSJldmVub2RkIiBjbGlwLXJ1bGU9ImV2ZW5vZGQiIGQ9Ik00LjUgOS4xQzQuNSA0LjkyIDcuODc1IDEuNSAxMiAxLjVDMTYuMTI1IDEuNSAxOS41IDQuOTIgMTkuNSA5LjFDMTkuNSAxMy45MTM1IDEzLjcyMjQgMTkuMzEyNCAxMi43NzcgMjAuMTk1OEMxMi43MTQ5IDIwLjI1MzkgMTIuNjczNiAyMC4yOTI0IDEyLjY1NjIgMjAuMzFDMTIuNDY4OCAyMC40MDUgMTIuMTg3NSAyMC41IDEyIDIwLjVDMTEuODEyNSAyMC41IDExLjUzMTIgMjAuNDA1IDExLjM0MzggMjAuMzFDMTEuMzI2NCAyMC4yOTI0IDExLjI4NTEgMjAuMjUzOSAxMS4yMjMgMjAuMTk1OEMxMC4yNzc2IDE5LjMxMjQgNC41IDEzLjkxMzUgNC41IDkuMVpNNi4zNzUgOS4xQzYuMzc1IDEyLjMzIDEwLjAzMTIgMTYuNDE1IDEyIDE4LjMxNUMxMy45Njg4IDE2LjQxNSAxNy42MjUgMTIuMjM1IDE3LjYyNSA5LjFDMTcuNjI1IDUuOTY1IDE1LjA5MzggMy40IDEyIDMuNEM4LjkwNjI1IDMuNCA2LjM3NSA1Ljk2NSA2LjM3NSA5LjFaTTguMjUgOS4xQzguMjUgNy4wMSA5LjkzNzUgNS4zIDEyIDUuM0MxNC4wNjI1IDUuMyAxNS43NSA3LjAxIDE1Ljc1IDkuMUMxNS43NSAxMS4xOSAxNC4wNjI1IDEyLjkgMTIgMTIuOUM5LjkzNzUgMTIuOSA4LjI1IDExLjE5IDguMjUgOS4xWk0xMC4xMjUgOS4xQzEwLjEyNSAxMC4xNDUgMTAuOTY4OCAxMSAxMiAxMUMxMy4wMzEyIDExIDEzLjg3NSAxMC4xNDUgMTMuODc1IDkuMUMxMy44NzUgOC4wNTUgMTMuMDMxMiA3LjIgMTIgNy4yQzEwLjk2ODggNy4yIDEwLjEyNSA4LjA1NSAxMC4xMjUgOS4xWk01LjA3MzMyIDE2Ljg3NDVDNS41NTYyNyAxNi42MDY2IDUuNzMwNjEgMTUuOTk3OSA1LjQ2MjcgMTUuNTE0OUM1LjE5NDggMTUuMDMyIDQuNTg2MSAxNC44NTc2IDQuMTAzMTUgMTUuMTI1NUMyLjc0Mzg0IDE1Ljg3OTYgMiAxNi45NTE1IDIgMTguMjVDMiAxOS4xMTYxIDIuNDI1NTEgMTkuODUwNyAzLjAwNTQ4IDIwLjQyMjFDMy41ODE5MyAyMC45ODk5IDQuMzY0NzYgMjEuNDU1MyA1LjI1MTQyIDIxLjgyNDdDNy4wMjkxMyAyMi41NjU0IDkuNDE1NjkgMjMgMTIgMjNDMTQuNTg0MyAyMyAxNi45NzA5IDIyLjU2NTQgMTguNzQ4NiAyMS44MjQ3QzE5LjYzNTIgMjEuNDU1MyAyMC40MTgxIDIwLjk4OTkgMjAuOTk0NSAyMC40MjIxQzIxLjU3NDUgMTkuODUwNyAyMiAxOS4xMTYxIDIyIDE4LjI1QzIyIDE2Ljk1MTUgMjEuMjU2MiAxNS44Nzk2IDE5Ljg5NjkgMTUuMTI1NUMxOS40MTM5IDE0Ljg1NzYgMTguODA1MiAxNS4wMzIgMTguNTM3MyAxNS41MTQ5QzE4LjI2OTQgMTUuOTk3OSAxOC40NDM3IDE2LjYwNjYgMTguOTI2NyAxNi44NzQ1QzE5LjgyNzEgMTcuMzczOSAyMCAxNy44NjAxIDIwIDE4LjI1QzIwIDE4LjQxOTQgMTkuOTIxOCAxOC42NzEzIDE5LjU5MSAxOC45OTczQzE5LjI1NjUgMTkuMzI2NyAxOC43MjE0IDE5LjY2OTQgMTcuOTc5MyAxOS45Nzg2QzE2LjQ5OTcgMjAuNTk1MSAxNC4zODYzIDIxIDEyIDIxQzkuNjEzNzUgMjEgNy41MDAzMSAyMC41OTUxIDYuMDIwNjUgMTkuOTc4NkM1LjI3ODY0IDE5LjY2OTQgNC43NDM0NSAxOS4zMjY3IDQuNDA5MDUgMTguOTk3M0M0LjA3ODE3IDE4LjY3MTMgNCAxOC40MTk0IDQgMTguMjVDNCAxNy44NjAxIDQuMTcyOTUgMTcuMzczOSA1LjA3MzMyIDE2Ljg3NDVaIiBmaWxsPSIjMUQyNjMyIi8+Cjwvc3ZnPgo="

	actionIdPrefix = "com.steadybit.extension_k6"
	actionIcon     = "data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjEiIGhlaWdodD0iMjAiIHZpZXdCb3g9IjAgMCAyMSAyMCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48cGF0aCBkPSJNMTkuNjY2IDE4LjMzNEgxLjMzM0w3LjQzNiA1LjUyOWwzLjY3NyAyLjY1OEwxNS45MDguODMzbDMuNzU4IDE3LjV6bS02LjcyMi0yLjc2NmguMDRjLjQ1MyAwIC44OS0uMTcyIDEuMjE3LS40ODFhMS41NjggMS41NjggMCAwMC41MjMtMS4xODQgMS40MTcgMS40MTcgMCAwMC0uNTA0LTEuMTM2IDEuNTQ2IDEuNTQ2IDAgMDAtMS4wNDctLjQ0M2gtLjAzYS41NTIuNTUyIDAgMDAtLjE1Mi4wMmwuOTY4LTEuNDE0LS43NzEtLjUzLS4zNjUuNTMtLjkzMyAxLjRjLS4xNi4yMzMtLjI5NC40MzctLjM3Ny41OC0uMDg2LjE1LS4xNi4zMDctLjIyMi40NjgtLjA3LjE3Mi0uMTA2LjM1Ni0uMTA2LjU0YTEuNTQ1IDEuNTQ1IDAgMDAuNTE3IDEuMTcxYy4zMjMuMzEuNzU1LjQ4MiAxLjIwNi40ODFsLjAzNi0uMDAyem0tNC4wOTgtMS41MjNsMS4wNjggMS40ODZoMS4xNDNMOS44IDEzLjgwN2wxLjExNi0xLjUyNS0uNzQxLS41MDQtLjMyNy40MjUtMS4wMDQgMS4zOTJ2LTIuOGwtMS0uODAxdjUuNTM3aDF2LTEuNDg4bC4wMDIuMDAyem00LjEuNTk1YS43NDIuNzQyIDAgMDEtLjUyLS4yMTIuNzE3LjcxNyAwIDAxMC0xLjAyNC43NDIuNzQyIDAgMDEuNTItLjIxMWguMDA2YS43MjkuNzI5IDAgMDEuNTE5LjIxOC42NzYuNjc2IDAgMDEuMjIyLjUwMS43My43MyAwIDAxLS4yMjIuNTE0Ljc1NC43NTQgMCAwMS0uNTI1LjIxMnYuMDAyeiIgZmlsbD0iY3VycmVudENvbG9yIi8+PC9zdmc+"

	// k6VusParameter is named after the k6 option it is passed as, so it needs no mapping.
	k6VusParameter = "K6_VUS"
	// cloudRunMarker precedes the cloud run ID in k6's output
	cloudRunMarker = "output: https://app.k6.io/runs/"
)

type K6LoadTestRunState struct {
	Command     []string  `json:"command"`
	Pid         int       `json:"pid"`
	CmdStateID  string    `json:"cmdStateId"`
	ExecutionId uuid.UUID `json:"executionId"`
	CloudRunId  string    `json:"cloudRunId"`
}

type K6LoadTestRunConfig struct {
	Environment []map[string]string
	File        string
}

func getActionDescription(actionId string, label string, description string, hint *action_kit_api.ActionHint) *action_kit_api.ActionDescription {
	return &action_kit_api.ActionDescription{
		Id:          actionId,
		Label:       label,
		Description: description,
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(actionIcon),
		Technology:  new("k6"),
		Kind:        action_kit_api.LoadTest,
		TimeControl: action_kit_api.TimeControlInternal,
		Hint:        hint,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:        "file",
				Label:       "k6 script or archive",
				Description: new("Upload a single k6 script (.js). If your script imports other local files, bundle them with `k6 archive script.js` and upload the resulting archive (.tar)."),
				Type:        action_kit_api.ActionParameterTypeFile,
				Required:    new(true),
				AcceptedFileTypes: new([]string{
					".js",
					".tar",
				}),
				Order: new(1),
			},
			{
				Name:          "duration",
				Label:         "Duration",
				Description:   new("How long the load test runs. Overrides the duration and stages of the script (passed as `K6_DURATION`). Leave empty to use the script's options. Can't be combined with k6 scenarios."),
				Type:          action_kit_api.ActionParameterTypeDuration,
				DurationUnits: new([]action_kit_api.DurationUnit{action_kit_api.DurationUnitSeconds, action_kit_api.DurationUnitMinutes, action_kit_api.DurationUnitHours}),
				MinValue:      new(0),
				Required:      new(false),
				Order:         new(2),
			},
			{
				Name:        k6VusParameter,
				Label:       "Virtual users",
				Description: new("Number of virtual users (passed as `K6_VUS`). Leave empty to use the script's options. Can't be combined with k6 scenarios."),
				Type:        action_kit_api.ActionParameterTypeInteger,
				MinValue:    new(1),
				Required:    new(false),
				Order:       new(3),
			},
			{
				Name:        "environment",
				Label:       "Environment variables",
				Description: new("Environment variables which will be accessible in your k6 script by `${__ENV.foobar}`."),
				Type:        action_kit_api.ActionParameterTypeKeyValue,
				Required:    new(false),
				Order:       new(4),
			},
		},
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("5s"),
		}),
		Stop: new(action_kit_api.MutatingEndpointReference{}),
	}
}

func prepare(state *K6LoadTestRunState, request action_kit_api.PrepareActionRequestBody, command []string) (*action_kit_api.PrepareResult, error) {
	var config K6LoadTestRunConfig
	if err := extconversion.Convert(request.Config, &config); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the config", err)
	}

	state.ExecutionId = request.ExecutionId

	envArgs := environmentArgs(config.Environment)
	overrides := optionOverrides(request.Config)

	// Duration replaces all scenarios of the script with a single default one, and VUs alone is ignored by them:
	// neither is what the user asked for, so refuse to run instead.
	if len(overrides) > 0 && scriptDefinesScenarios(config.File, envArgs) {
		return &action_kit_api.PrepareResult{
			Error: &action_kit_api.ActionKitError{
				Title:  scenariosConflictTitle,
				Detail: new(scenariosConflictDetail),
				Status: extutil.Ptr(action_kit_api.Errored),
			},
		}, nil
	}

	// The overrides go last, so they win over the same keys set in the environment parameter.
	state.Command = slices.Concat(command, envArgs, overrides)
	return nil, nil
}

// k6EnvAllowList are the variables of the extension's environment, besides the K6_* ones configuring k6 itself, that
// k6 needs to run.
var k6EnvAllowList = []string{
	"PATH", "HOME", "TMPDIR", "TZ",
	"SSL_CERT_FILE", "SSL_CERT_DIR",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
	// for the bundled xk6-kubernetes
	"KUBERNETES_SERVICE_HOST", "KUBERNETES_SERVICE_PORT", "KUBECONFIG",
}

// k6Environment returns the environment for the k6 processes. The script can read it through __ENV and
// /proc/self/environ, so the extension's own configuration and secrets (e.g. STEADYBIT_EXTENSION_CLOUD_API_TOKEN)
// are left out, even if they are in the configured allow list.
func k6Environment() []string {
	var env []string
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "STEADYBIT_EXTENSION_") {
			continue
		}
		if strings.HasPrefix(key, "K6_") || slices.Contains(k6EnvAllowList, key) || slices.Contains(config.Config.K6EnvAllowList, key) {
			env = append(env, entry)
		}
	}
	return env
}

// environmentArgs turns the environment parameter into k6 "--env KEY=VALUE" arguments.
func environmentArgs(environment []map[string]string) []string {
	var args []string
	for _, value := range environment {
		args = append(args, "--env", fmt.Sprintf("%s=%s", value["key"], value["value"]))
	}
	return args
}

// secretArgs are the arguments carrying user values that may be secrets ("--env KEY=VALUE", "-e KEY=VALUE" and the
// "--env=KEY=VALUE" form). K6_DURATION and K6_VUS are set by the extension and stay readable, also in k6's output.
var secretArgs = extmask.Args{
	Flags:    []string{"--env", "-e"},
	Prefixes: []string{"--env=", "-e="},
	Keep:     []string{"K6_DURATION", k6VusParameter},
}

// logMaskers holds, per running k6 command (by its CmdState id), the masker for what the extension logs and shows of
// k6's output. It stays in the extension's memory: the action state goes to the platform.
var logMaskers sync.Map

// startLogMasking registers the values to hide in what the extension logs of k6's output: the values of "Environment
// variables" whose name looks secret, and the cloud token. Other values are plain settings and stay readable.
func startLogMasking(cmdStateId string, command []string, token string) {
	logMaskers.Store(cmdStateId, extmask.NewMasker(append(secretArgs.SecretValues(command), token)...))
}

// logMasker returns the masker of a command; nil (which hides nothing) if there is none.
func logMasker(cmdStateId string) *extmask.Masker {
	m, _ := logMaskers.Load(cmdStateId)
	masker, _ := m.(*extmask.Masker)
	return masker
}

// maskLines returns a masked copy of k6's output lines for the pod log, the run log and the k6_log.txt artifact. The
// extension parses the unmasked lines, so the cloud run ID and k6's error message are found as before.
func maskLines(masker *extmask.Masker, lines []string) []string {
	masked := make([]string, len(lines))
	for i, line := range lines {
		masked[i] = masker.Mask(line)
	}
	return masked
}

// optionOverrides turns the Duration and Virtual users parameters into the k6 options K6_DURATION / K6_VUS. k6 reads
// them from --env as well, overriding the script's options (also those of an archive). Unset or 0 values are left out.
func optionOverrides(config map[string]any) []string {
	var args []string
	if durationMs := extutil.ToInt64(config["duration"]); durationMs > 0 {
		args = append(args, "--env", fmt.Sprintf("K6_DURATION=%s", formatK6Duration(durationMs)))
	}
	if vus := extutil.ToInt64(config[k6VusParameter]); vus > 0 {
		args = append(args, "--env", fmt.Sprintf("%s=%d", k6VusParameter, vus))
	}
	return args
}

// formatK6Duration converts an ActionKit duration (milliseconds) into a k6 duration, e.g. 30000 -> "30s".
func formatK6Duration(ms int64) string {
	if ms%1000 == 0 {
		return fmt.Sprintf("%ds", ms/1000)
	}
	return fmt.Sprintf("%dms", ms)
}

func start(state *K6LoadTestRunState, token string) (*action_kit_api.StartResult, error) {
	log.Info().Msgf("Starting k6 load test with command: %s", secretArgs.Join(state.Command))
	cmd := exec.Command(state.Command[0], state.Command[1:]...)
	cmd.Env = k6Environment()
	if token != "" {
		cmd.Env = append(cmd.Env, fmt.Sprintf("K6_CLOUD_TOKEN=%s", token))
	}
	cmdState := extcmd.NewCmdState(cmd)
	// k6 prints what scripts log, so secret values passed to it must not show in what the extension logs
	startLogMasking(cmdState.Id, state.Command, token)
	state.CmdStateID = cmdState.Id
	err := cmd.Start()
	if err != nil {
		return nil, extension_kit.ToError("Failed to start command", err)
	}

	state.Pid = cmd.Process.Pid
	go func() {
		cmdErr := cmdState.Wait()
		if cmdErr != nil {
			log.Warn().Msgf("Failed to execute k6: %s", cmdErr)
		}
	}()
	log.Info().Msgf("Started load test.")

	state.Command = nil
	return nil, nil
}

func status(state *K6LoadTestRunState) (*action_kit_api.StatusResult, error) {
	log.Debug().Msgf("Checking K6 status for %d\n", state.Pid)

	// load the masker first: stop removes the command state before the masker, so a status running alongside stop
	// either gets both or returns below without reading any output
	masker := logMasker(state.CmdStateID)
	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		return nil, extension_kit.ToError("Failed to find command state", err)
	}

	var result action_kit_api.StatusResult

	// check if k6 is still running
	exitCode := cmdState.ExitCode()
	stdOut := cmdState.GetLines(false)
	addCloudRunIdToState(stdOut, state)
	logged := maskLines(masker, stdOut)
	stdOutToLog(logged)
	if exitCode == -1 {
		log.Debug().Msgf("K6 is still running")
		result.Completed = false
	} else if exitCode == 0 {
		log.Info().Msgf("K6 run completed successfully")
		result.Completed = true
	} else if exitCode == 97 || exitCode == 99 {
		log.Info().Msgf("K6 run completed with threshold failures")
		result.Completed = true
		result.Error = &action_kit_api.ActionKitError{
			Status: extutil.Ptr(action_kit_api.Failed),
			Title:  "Some thresholds have failed",
		}
	} else {
		title := fmt.Sprintf("k6 run failed with exit code %d", exitCode)
		stdOutError := extractErrorFromStdOut(stdOut)
		if stdOutError != nil {
			title = masker.Mask(*stdOutError)
		}
		result.Completed = true
		result.Error = &action_kit_api.ActionKitError{
			Status: extutil.Ptr(action_kit_api.Errored),
			Title:  title,
		}
	}

	filename := fmt.Sprintf("/tmp/steadybit/%v/k6_log.txt", state.ExecutionId) //Folder is managed by action_kit_sdk's file download handling
	if err := extfile.AppendToFile(filename, logged); err != nil {
		return nil, extension_kit.ToError("Failed to append log to file", err)
	}
	messages := stdOutToMessages(logged)
	log.Debug().Msgf("Returning %d messages", len(messages))

	result.Messages = new(messages)
	return &result, nil
}

func addCloudRunIdToState(lines []string, state *K6LoadTestRunState) {
	for _, line := range lines {
		trimmed := strings.TrimSpace(strings.ReplaceAll(line, "\n", ""))
		cloudRunId := substringAfter(trimmed, cloudRunMarker)
		if cloudRunId != nil {
			log.Info().Msgf("Found cloud run id: %s", *cloudRunId)
			state.CloudRunId = *cloudRunId
		}
	}
}

func substringAfter(value string, a string) *string {
	pos := strings.LastIndex(value, a)
	if pos == -1 {
		return nil
	}
	adjustedPos := pos + len(a)
	if adjustedPos >= len(value) {
		return nil
	}
	return new(value[adjustedPos:])
}

func stdOutToLog(lines []string) {
	for _, line := range lines {
		trimmed := strings.TrimSpace(strings.ReplaceAll(line, "\n", ""))
		if len(trimmed) > 0 {
			log.Info().Msgf("---- %s", trimmed)
		}
	}
}

func stdOutToMessages(lines []string) []action_kit_api.Message {
	messages := make([]action_kit_api.Message, 0)
	for _, line := range lines {
		trimmed := strings.TrimSpace(strings.ReplaceAll(line, "\n", ""))
		if len(trimmed) > 0 {
			messages = append(messages, action_kit_api.Message{
				Level:   extutil.Ptr(action_kit_api.Info),
				Message: trimmed,
			})
		}
	}
	return messages
}

func extractErrorFromStdOut(lines []string) *string {
	//Find error, last log lines first
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "level=error") {
			split := strings.SplitAfter(lines[i], "msg=")
			if len(split) > 1 {
				return &split[1]
			}
		}
	}
	return nil
}

func stop(state *K6LoadTestRunState) (*action_kit_api.StopResult, error) {
	if state.CmdStateID == "" {
		log.Info().Msg("K6 not yet started, nothing to stop.")
		return nil, nil
	}

	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		// Already stopped by an earlier stop call (the state is removed below), or lost with an extension restart, which
		// also ends the k6 process. Not an error, so that a retried stop can still reach the cloud stop.
		return &action_kit_api.StopResult{
			Messages: &action_kit_api.Messages{
				{Level: new(action_kit_api.Warn), Message: "The local k6 process was already stopped, its output is no longer available."},
			},
		}, nil
	}
	extcmd.RemoveCmdState(state.CmdStateID)
	masker := logMasker(state.CmdStateID)
	logMaskers.Delete(state.CmdStateID)

	// kill k6 if it is still running
	var pid = state.Pid
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil, extension_kit.ToError("Failed to find process", err)
	}
	_ = process.Kill()

	// read Stout and Stderr and send it as Messages
	// the last line may end partway through a value: k6 is killed and the rest is never read
	lines := cmdState.GetLines(true)
	logged := maskLines(masker, lines)
	if n := len(lines); n > 0 && !strings.HasSuffix(lines[n-1], "\n") {
		logged[n-1] = masker.MaskPartial(lines[n-1])
	}
	stdOutToLog(logged)
	filename := fmt.Sprintf("/tmp/steadybit/%v/k6_log.txt", state.ExecutionId) //Folder is managed by action_kit_sdk's file download handling
	if err := extfile.AppendToFile(filename, logged); err != nil {
		return nil, extension_kit.ToError("Failed to append log to file", err)
	}
	messages := stdOutToMessages(logged)

	// read return code and send it as Message
	exitCode := cmdState.ExitCode()
	if exitCode != 0 && exitCode != -1 {
		messages = append(messages, action_kit_api.Message{
			Level:   extutil.Ptr(action_kit_api.Error),
			Message: fmt.Sprintf("k6 run failed with exit code %d", exitCode),
		})
	}

	metricsFilename := fmt.Sprintf("/tmp/steadybit/%v/metrics.json", state.ExecutionId)

	artifacts := make([]action_kit_api.Artifact, 0)
	if artifacts, err = appendFileArtifact(artifacts, filename, "$(experimentKey)_$(executionId)_k6_log.txt"); err != nil {
		return nil, err
	}
	if artifacts, err = appendFileArtifact(artifacts, metricsFilename, "$(experimentKey)_$(executionId)_k6_metrics.json"); err != nil {
		return nil, err
	}

	log.Debug().Msgf("Returning %d messages", len(messages))
	return &action_kit_api.StopResult{
		Artifacts: new(artifacts),
		Messages:  new(messages),
	}, nil
}

func filter[T any](ss []T, test func(T) bool) (ret []T) {
	for _, s := range ss {
		if test(s) {
			ret = append(ret, s)
		}
	}
	return
}

// artifactZipThreshold is the size above which an artifact is zipped before being
// base64 encoded into the response.
const artifactZipThreshold = 1000000

// appendFileArtifact appends the file at path as an artifact named label. Files
// larger than artifactZipThreshold are zipped first, with ".zip" replacing the
// extension in both the file name and the label. A missing file is skipped.
func appendFileArtifact(artifacts []action_kit_api.Artifact, path, label string) ([]action_kit_api.Artifact, error) {
	stats, err := os.Stat(path)
	if err != nil {
		return artifacts, nil
	}

	if stats.Size() > artifactZipThreshold {
		zipped := replaceExtension(path, ".zip")
		log.Info().Msgf("Zipping %s to %s", path, zipped)
		if err := zipFile(path, zipped); err != nil {
			return artifacts, extension_kit.ToError(fmt.Sprintf("Failed to zip %s", path), err)
		}
		path, label = zipped, replaceExtension(label, ".zip")
	}

	content, err := extfile.File2Base64(path)
	if err != nil {
		return artifacts, err
	}
	return append(artifacts, action_kit_api.Artifact{Label: label, Data: content}), nil
}

func replaceExtension(path, ext string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + ext
}

// zipFile writes src into a newly created zip archive at dst, stored under src's
// base name.
func zipFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	w := zip.NewWriter(out)
	entry, err := w.Create(filepath.Base(src))
	if err != nil {
		return err
	}
	if _, err := io.Copy(entry, in); err != nil {
		return err
	}
	return w.Close()
}
