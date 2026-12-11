package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-browser-tools/browser"
)

// outputs are the values later steps can read from this function's steps with
// ${{ steps.<id>.outputs.<name> }}. They carry the same locations the install
// commands export through $BASH_ENV, for steps that do not run in bash.
var outputs = []functionyaml.Output{
	{Name: "chrome-path", Type: "string", Description: "Absolute path of the Chrome, Chromium or Chrome for Testing binary this step installed or found, as exported to CHROME_BIN"},
	{Name: "firefox-path", Type: "string", Description: "Absolute path of the Firefox binary this step installed or found, as exported to FIREFOX_BIN"},
	{Name: "edge-path", Type: "string", Description: "Absolute path of the Microsoft Edge binary this step installed or found"},
	{Name: "chromedriver-path", Type: "string", Description: "Absolute path of the ChromeDriver binary this step installed, or found already installed in the install directory"},
	{Name: "geckodriver-path", Type: "string", Description: "Absolute path of the geckodriver binary this step installed, or found already installed in the install directory"},
	{Name: "edge-driver-path", Type: "string", Description: "Absolute path of the Edge WebDriver binary this step installed"},
	{Name: "display", Type: "string", Description: "X display Xvfb is running on, as exported to DISPLAY, such as :99"},
}

// setOutputs publishes what the run installed or started. An output with no
// value is left unset, so a step reading it fails rather than getting an empty
// string.
func setOutputs(ctx context.Context, client *sdk.Client, result browser.Result) error {
	values := []struct{ name, value string }{
		{"chrome-path", result.ChromePath},
		{"firefox-path", result.FirefoxPath},
		{"edge-path", result.EdgePath},
		{"chromedriver-path", result.ChromeDriverPath},
		{"geckodriver-path", result.GeckodriverPath},
		{"edge-driver-path", result.EdgeDriverPath},
		{"display", result.Display},
	}
	for _, v := range values {
		if v.value == "" {
			continue
		}
		if err := setOutput(ctx, client, v.name, v.value); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
