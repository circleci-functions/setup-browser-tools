package browser

// Result holds the locations an Installer run settled on. A field is empty
// when the run did not install or start the thing it names.
type Result struct {
	ChromePath       string
	FirefoxPath      string
	EdgePath         string
	ChromeDriverPath string
	GeckodriverPath  string
	EdgeDriverPath   string
	Display          string
}

func (r *Result) recordBrowserPath(env, path string) {
	switch {
	case env == chromeBinEnv && r.ChromePath == "":
		r.ChromePath = path
	case env == firefoxBinEnv && r.FirefoxPath == "":
		r.FirefoxPath = path
	}
}
