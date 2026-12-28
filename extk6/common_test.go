package extk6

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/steadybit/extension-k6/config"
)

func Test_substringAfter(t *testing.T) {
	type args struct {
		value string
		after string
	}
	tests := []struct {
		name string
		args args
		want *string
	}{
		{name: "match", args: args{value: "abc", after: "b"}, want: new("c")},
		{name: "no match", args: args{value: "aaa", after: "b"}, want: nil},
		{name: "no match after last", args: args{value: "abc", after: "c"}, want: nil},
		{name: "empty", args: args{value: "", after: "b"}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := substringAfter(tt.args.value, tt.args.after); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("substringAfter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_extractErrorFromStdOut(t *testing.T) {
	type args struct {
		lines []string
	}
	tests := []struct {
		name string
		args args
		want *string
	}{
		{name: "match", args: args{lines: []string{"abc", "def", "level=error msg=something"}}, want: new("something")},
		{name: "no match", args: args{lines: []string{"abc", "def", "level=debug msg=something"}}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractErrorFromStdOut(tt.args.lines); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("extractErrorFromStdOut() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_k6Environment(t *testing.T) {
	t.Setenv("STEADYBIT_EXTENSION_CLOUD_API_TOKEN", "secret")
	t.Setenv("SOME_OTHER_SECRET", "secret")
	t.Setenv("KUBERNETES_SERVICE_HOST", "10.0.0.1")
	t.Setenv("K6_PROMETHEUS_RW_SERVER_URL", "http://prometheus:9090/api/v1/write")
	t.Setenv("HTTPS_PROXY", "http://proxy:3128")

	env := k6Environment()

	for _, want := range []string{"K6_PROMETHEUS_RW_SERVER_URL=http://prometheus:9090/api/v1/write", "HTTPS_PROXY=http://proxy:3128", "KUBERNETES_SERVICE_HOST=10.0.0.1"} {
		if !slices.Contains(env, want) {
			t.Errorf("k6Environment() is missing %q", want)
		}
	}
	for _, entry := range env {
		if strings.HasPrefix(entry, "STEADYBIT_EXTENSION_CLOUD_API_TOKEN=") || strings.HasPrefix(entry, "SOME_OTHER_SECRET=") {
			t.Errorf("k6Environment() leaks %q", entry)
		}
	}
}

func Test_k6Environment_withAllowList(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config.K6EnvAllowList = []string{"MY_APP_URL", "STEADYBIT_EXTENSION_CLOUD_API_TOKEN"}

	t.Setenv("MY_APP_URL", "http://app:8080")
	t.Setenv("MY_APP_PASSWORD", "secret")
	t.Setenv("STEADYBIT_EXTENSION_CLOUD_API_TOKEN", "secret")
	t.Setenv("HTTPS_PROXY", "http://proxy:3128")

	env := k6Environment()

	for _, want := range []string{"MY_APP_URL=http://app:8080", "HTTPS_PROXY=http://proxy:3128"} {
		if !slices.Contains(env, want) {
			t.Errorf("k6Environment() is missing %q", want)
		}
	}
	for _, entry := range env {
		if strings.HasPrefix(entry, "STEADYBIT_EXTENSION_CLOUD_API_TOKEN=") || strings.HasPrefix(entry, "MY_APP_PASSWORD=") {
			t.Errorf("k6Environment() leaks %q", entry)
		}
	}
}

func Test_maskedCommand(t *testing.T) {
	command := []string{"k6", "run", "script.js", "--env", "API_KEY=secret", "-e", "PASSWORD=a=b", "--env", "NOVALUE", "--env=TOKEN=t0k3n", "--env", "K6_DURATION=30s", "--env", "K6_VUS=10", "--out", "json=metrics.json"}
	got := secretArgs.Join(command)
	want := "k6 run script.js --env API_KEY=*** -e PASSWORD=*** --env NOVALUE --env=TOKEN=*** --env K6_DURATION=30s --env K6_VUS=10 --out json=metrics.json"
	if got != want {
		t.Errorf("secretArgs.Join() = %q, want %q", got, want)
	}
	if command[4] != "API_KEY=secret" {
		t.Errorf("secretArgs.Join() modified the command: %v", command)
	}
	if values := secretArgs.Values(command); !slices.Equal(values, []string{"secret", "a=b", "t0k3n"}) {
		t.Errorf("secretArgs.Values() = %v", values)
	}
}
