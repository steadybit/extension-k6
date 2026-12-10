/*
 * Copyright 2024 steadybit GmbH. All rights reserved.
 */

package extk6

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-k6/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extconversion"
	"net/http"
)

type k6LoadTestCloudAction struct {
	baseUrl string
}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[K6LoadTestRunState]           = (*k6LoadTestCloudAction)(nil)
	_ action_kit_sdk.ActionWithStatus[K6LoadTestRunState] = (*k6LoadTestCloudAction)(nil)
	_ action_kit_sdk.ActionWithStop[K6LoadTestRunState]   = (*k6LoadTestCloudAction)(nil)
)

func NewK6LoadTestCloudAction() action_kit_sdk.Action[K6LoadTestRunState] {
	return &k6LoadTestCloudAction{}
}

func (l *k6LoadTestCloudAction) NewEmptyState() K6LoadTestRunState {
	return K6LoadTestRunState{}
}

func (l *k6LoadTestCloudAction) Describe() action_kit_api.ActionDescription {
	return *getActionDescription(fmt.Sprintf("%s.cloud", actionIdPrefix), "k6 Cloud", "Execute a k6 load test using k6 Cloud.", nil)
}

func (l *k6LoadTestCloudAction) Prepare(_ context.Context, state *K6LoadTestRunState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	var runConfig K6LoadTestRunConfig
	if err := extconversion.Convert(request.Config, &runConfig); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the runConfig", err)
	}
	command := []string{"k6", "cloud", "run", runConfig.File}
	return prepare(state, request, command)
}

func (l *k6LoadTestCloudAction) Start(_ context.Context, state *K6LoadTestRunState) (*action_kit_api.StartResult, error) {
	log.Info().Msg("Using K6 cloud with the configured API token")
	return start(state, config.Config.CloudApiToken)
}

func (l *k6LoadTestCloudAction) Status(_ context.Context, state *K6LoadTestRunState) (*action_kit_api.StatusResult, error) {
	return status(state)
}

func (l *k6LoadTestCloudAction) Stop(_ context.Context, state *K6LoadTestRunState) (*action_kit_api.StopResult, error) {
	var cloudErr error
	if state.CloudRunId != "" {
		running, err := isCloudRunStillRunning(state.CloudRunId)
		if err != nil {
			cloudErr = err
		} else if running {
			cloudErr = stopCloudRun(state.CloudRunId)
		}
	}

	// Always stop the local k6 process and collect its artifacts, even if the cloud run could not be checked or stopped.
	result, err := stop(state)
	if err != nil {
		if cloudErr != nil {
			// Only one error can be returned; keep the cloud one visible, the run may still use quota.
			log.Error().Err(cloudErr).Msgf("Failed to stop the k6 cloud run %s, it may still be running.", state.CloudRunId)
		}
		return result, err
	}
	if cloudErr == nil {
		return result, nil
	}
	if result == nil {
		result = &action_kit_api.StopResult{}
	}
	result.Error = &action_kit_api.ActionKitError{
		Title:  fmt.Sprintf("Failed to stop k6 Cloud run %s", state.CloudRunId),
		Detail: new(fmt.Sprintf("The run may still be running: %s", cloudErr.Error())),
		Status: new(action_kit_api.Errored),
	}
	return result, nil
}

func isCloudRunStillRunning(cloudRunId string) (bool, error) {
	r, err := http.NewRequest("GET", fmt.Sprintf("%s/loadtests/v2/runs/%s", config.Config.CloudApiBaseUrl, cloudRunId), nil)
	if err != nil {
		return false, fmt.Errorf("failed to get k6 cloud status: %w", err)
	}
	r.Header.Add("Authorization", fmt.Sprintf("token %s", config.Config.CloudApiToken))
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return false, fmt.Errorf("failed to get k6 cloud status: %s", err.Error())
	}
	defer func() { _ = res.Body.Close() }()
	if !(res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices) {
		return false, fmt.Errorf("failed to get k6 cloud status: %d - %s", res.StatusCode, res.Status)
	}

	var status StatusResponse
	if err := json.NewDecoder(res.Body).Decode(&status); err != nil {
		return false, fmt.Errorf("failed to get k6 cloud status: %s", err.Error())
	}

	return status.K6Run.RunStatus < 3, nil
}

func stopCloudRun(cloudRunId string) error {
	r, err := http.NewRequest("POST", fmt.Sprintf("%s/loadtests/v2/runs/%s/stop", config.Config.CloudApiBaseUrl, cloudRunId), bytes.NewBufferString("{}"))
	if err != nil {
		return fmt.Errorf("failed to stop k6 cloud: %w", err)
	}
	r.Header.Add("Content-Type", "application/json")
	r.Header.Add("Authorization", fmt.Sprintf("token %s", config.Config.CloudApiToken))

	log.Info().Msgf("Stop K6 cloud at %s", r.URL)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return fmt.Errorf("failed to stop k6 cloud: %w", err)
	}

	defer func() { _ = res.Body.Close() }()
	if !(res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices) {
		return fmt.Errorf("failed to stop k6 cloud: HTTP status %s", res.Status)
	}
	log.Info().Msg("K6 cloud stop requested.")
	return nil
}

type StatusResponse struct {
	K6Run RunStatus `json:"k6-run"`
}

type RunStatus struct {
	// Values: https://k6.io/docs/cloud/cloud-reference/cloud-rest-api/test-runs/#read-load-test-run
	RunStatus int    `json:"run_status"`
	Started   string `json:"started"`
	Ended     string `json:"ended"`
}
