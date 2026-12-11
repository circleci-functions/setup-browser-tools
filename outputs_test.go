package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
	"github.com/circleci-functions/toolkit/sdk/sdktest"

	"github.com/circleci-functions/setup-browser-tools/browser"
)

func TestSetOutputs(t *testing.T) {
	tests := []struct {
		name   string
		result browser.Result
		want   map[string]any
	}{
		{
			name:   "nothing installed sets nothing",
			result: browser.Result{},
			want:   map[string]any{},
		},
		{
			name: "everything set",
			result: browser.Result{
				ChromePath:       "/usr/bin/google-chrome-stable",
				FirefoxPath:      "/usr/local/bin/firefox",
				EdgePath:         "/usr/bin/microsoft-edge",
				ChromeDriverPath: "/usr/local/bin/chromedriver",
				GeckodriverPath:  "/usr/local/bin/geckodriver",
				EdgeDriverPath:   "/usr/local/bin/msedgedriver",
				Display:          ":99",
			},
			want: map[string]any{
				"chrome-path":       "/usr/bin/google-chrome-stable",
				"firefox-path":      "/usr/local/bin/firefox",
				"edge-path":         "/usr/bin/microsoft-edge",
				"chromedriver-path": "/usr/local/bin/chromedriver",
				"geckodriver-path":  "/usr/local/bin/geckodriver",
				"edge-driver-path":  "/usr/local/bin/msedgedriver",
				"display":           ":99",
			},
		},
		{
			name:   "only the display",
			result: browser.Result{Display: ":7"},
			want:   map[string]any{"display": ":7"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)

			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.result))

			assert.DeepEqual(t, srv.Outputs(), tc.want)
			for name := range srv.Outputs() {
				assert.Assert(t, isDeclared(name), "%s is set but not declared", name)
			}
		})
	}
}

func TestSetOutputsOutsideAJobIsNotAnError(t *testing.T) {
	t.Setenv(sdk.PluginURLEnvVar, "")
	dir, err := os.MkdirTemp("/tmp", "sbt")
	assert.NilError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv("TMPDIR", dir)

	err = setOutputs(context.Background(), sdk.NewDefault(), browser.Result{Display: ":99"})
	assert.NilError(t, err)
}

func TestSetOutputsFromARunStepIsNotAnError(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"this step cannot set outputs"}`))
	}))
	t.Cleanup(srv.Close)

	err := setOutputs(context.Background(), sdk.NewWithBaseURL(srv.URL), browser.Result{ChromePath: "/a", Display: ":99"})

	assert.NilError(t, err)
	assert.Equal(t, requests, 2)
}

func TestSetOutputsFailsOnOtherServerErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"output \"display\" is not declared"}`))
	}))
	t.Cleanup(srv.Close)

	err := setOutputs(context.Background(), sdk.NewWithBaseURL(srv.URL), browser.Result{Display: ":99"})

	assert.ErrorContains(t, err, "set output display")
	assert.ErrorContains(t, err, "is not declared")
}

func TestOutputsAreValid(t *testing.T) {
	assert.NilError(t, functionyaml.Validate(functionyaml.Descriptor{Name: "setup-browser-tools", Outputs: outputs}))
}

func TestEveryOutputIsSet(t *testing.T) {
	srv := sdktest.NewServer(t)
	all := browser.Result{
		ChromePath: "a", FirefoxPath: "b", ChromeDriverPath: "c",
		GeckodriverPath: "d", EdgeDriverPath: "e", EdgePath: "g", Display: "f",
	}

	assert.NilError(t, setOutputs(context.Background(), srv.Client(), all))

	for _, o := range outputs {
		_, ok := srv.Outputs()[o.Name]
		assert.Assert(t, ok, "%s is declared but never set", o.Name)
	}
}

func isDeclared(name string) bool {
	for _, o := range outputs {
		if o.Name == name {
			return true
		}
	}
	return false
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
