package cli

import (
	"errors"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-cli-go/internal/app"
	"github.com/totocaster/things-cli-go/internal/config"
	"github.com/totocaster/things-cli-go/internal/output"
)

type doctorResponse struct {
	App                  string `json:"app"`
	Version              string `json:"version"`
	ThingsAppPath        string `json:"things_app_path"`
	ThingsInstalled      bool   `json:"things_installed"`
	OsaScriptPath        string `json:"osascript_path,omitempty"`
	OsaScriptFound       bool   `json:"osascript_found"`
	AutomationPermission string `json:"automation_permission"`
	AutomationError      string `json:"automation_error,omitempty"`
	ConfigDir            string `json:"config_dir"`
	ConfigFile           string `json:"config_file"`
	ConfigExists         bool   `json:"config_exists"`
	CurrentTime          string `json:"current_time"`
}

func newDoctorCmd(runtime app.Runtime, options *rootOptions) *cobra.Command {
	var checkAutomation bool

	cmd := &cobra.Command{
		Use:     "doctor",
		Short:   "Check local requirements for controlling Things 3",
		Example: "  th doctor\n  th doctor --check-automation\n  th doctor --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			configDir, err := runtime.ConfigDir()
			if err != nil {
				return err
			}

			location := config.NewLocation(configDir)
			_, err = os.Stat(location.File)
			configExists := err == nil
			if err != nil && !os.IsNotExist(err) {
				return err
			}

			const thingsAppPath = "/Applications/Things3.app"
			thingsInstalled := false
			info, err := os.Stat(thingsAppPath)
			if err == nil {
				thingsInstalled = info.IsDir()
			}
			if err != nil && !os.IsNotExist(err) {
				return err
			}

			osaScriptPath, err := exec.LookPath("osascript")
			osaScriptFound := err == nil
			if err != nil {
				osaScriptPath = ""
			}

			response := doctorResponse{
				App:                  runtime.Build.Binary,
				Version:              runtime.Build.Version,
				ThingsAppPath:        thingsAppPath,
				ThingsInstalled:      thingsInstalled,
				OsaScriptPath:        osaScriptPath,
				OsaScriptFound:       osaScriptFound,
				AutomationPermission: "not_checked",
				ConfigDir:            location.Dir,
				ConfigFile:           location.File,
				ConfigExists:         configExists,
				CurrentTime:          runtime.Now().UTC().Format("2006-01-02T15:04:05Z07:00"),
			}

			if checkAutomation {
				if runtime.AutomationCheck == nil {
					response.AutomationPermission = "failed"
					response.AutomationError = "automation check is not configured"
				} else if err := runtime.AutomationCheck(cmd.Context()); err != nil {
					response.AutomationPermission = "failed"
					response.AutomationError = automationErrorMessage(err)
				} else {
					response.AutomationPermission = "ok"
				}
			}

			if !options.json {
				if err := output.Line(runtime.Stdout, "binary: %s", response.App); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "version: %s", response.Version); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "things_app: %s", formatCheck(response.ThingsInstalled, response.ThingsAppPath)); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "osascript: %s", formatCheck(response.OsaScriptFound, response.OsaScriptPath)); err != nil {
					return err
				}
				automationStatus := response.AutomationPermission
				if response.AutomationError != "" {
					automationStatus += " (" + response.AutomationError + ")"
				}
				if err := output.Line(runtime.Stdout, "automation_permission: %s", automationStatus); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "config_dir: %s", response.ConfigDir); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "config_file: %s", response.ConfigFile); err != nil {
					return err
				}
				if err := output.Line(runtime.Stdout, "config_exists: %t", response.ConfigExists); err != nil {
					return err
				}
				return output.Line(runtime.Stdout, "current_time: %s", response.CurrentTime)
			}

			return output.JSON(runtime.Stdout, response)
		},
	}

	cmd.Flags().BoolVar(&checkAutomation, "check-automation", false, "Run a read-only AppleScript check for macOS Automation permission")
	return cmd
}

func automationErrorMessage(err error) string {
	if errors.Is(err, os.ErrPermission) {
		return "permission denied"
	}
	return err.Error()
}

func formatCheck(ok bool, detail string) string {
	if !ok {
		return "missing"
	}
	if detail == "" {
		return "ok"
	}
	return "ok (" + detail + ")"
}
