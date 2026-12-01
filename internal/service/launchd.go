package service

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"howett.net/plist"
)

var runLaunchctl = func(args ...string) ([]byte, error) {
	//nolint:gosec // arguments are controlled
	cmd := exec.Command("launchctl", args...)
	return cmd.CombinedOutput()
}

// DefaultLabel is the launchd agent label for snappy.
const DefaultLabel = "com.cboone.snappy"

// PlistConfig holds the parameters for generating a launchd plist.
type PlistConfig struct {
	Label      string // launchd label (e.g., "com.cboone.snappy")
	BinaryPath string // absolute path to the snappy binary or its stable cask link
	LogDir     string // directory for stdout/stderr log files
	ConfigFile string // optional --config path; empty means use defaults
}

// Info describes the current state of the launchd agent.
type Info struct {
	Installed  bool
	Running    bool
	PID        int
	BinaryPath string // from the installed plist
	PlistPath  string
	Label      string
}

// generatedPlist defines the launchd agent plist structure for serialization
// via howett.net/plist. Using proper plist marshaling ensures XML-safe escaping
// of all values.
type generatedPlist struct {
	Label             string   `plist:"Label"`
	ProgramArguments  []string `plist:"ProgramArguments"`
	RunAtLoad         bool     `plist:"RunAtLoad"`
	KeepAlive         bool     `plist:"KeepAlive"`
	ProcessType       string   `plist:"ProcessType"`
	ThrottleInterval  int      `plist:"ThrottleInterval"`
	StandardOutPath   string   `plist:"StandardOutPath"`
	StandardErrorPath string   `plist:"StandardErrorPath"`
}

// PlistPath returns the expected plist file path for the given label:
// ~/Library/LaunchAgents/<label>.plist.
func PlistPath(label string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determining home directory: %w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

// GeneratePlist serializes the launchd plist XML for the given configuration.
// Values are properly XML-escaped via howett.net/plist.
func GeneratePlist(cfg PlistConfig) ([]byte, error) {
	logPath := LogPath(cfg.LogDir)
	args := []string{cfg.BinaryPath, "run"}
	if cfg.ConfigFile != "" {
		args = append(args, "--config", cfg.ConfigFile)
	}

	pl := generatedPlist{
		Label:             cfg.Label,
		ProgramArguments:  args,
		RunAtLoad:         true,
		KeepAlive:         true,
		ProcessType:       "Background",
		ThrottleInterval:  10,
		StandardOutPath:   logPath,
		StandardErrorPath: logPath,
	}

	data, err := plist.MarshalIndent(pl, plist.XMLFormat, "\t")
	if err != nil {
		return nil, fmt.Errorf("marshaling plist: %w", err)
	}
	return data, nil
}

// ResolveBinaryPath returns an absolute path to the running executable for use
// in a LaunchAgent plist.
func ResolveBinaryPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("finding executable path: %w", err)
	}
	return resolveBinaryPath(exe)
}

func resolveBinaryPath(exe string) (string, error) {
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolving symlinks: %w", err)
	}
	versionDir := filepath.Dir(resolved)
	caskDir := filepath.Dir(versionDir)
	if filepath.Base(resolved) != "snappy" || filepath.Base(caskDir) != "snappy-tm" {
		return resolved, nil
	}

	// Try the invocation path first because Caskroom itself may be a symlink.
	for _, path := range []string{exe, resolved} {
		prefix := caskPrefix(path)
		if prefix == "" {
			continue
		}
		staged := filepath.Join(prefix, "Caskroom", "snappy-tm", filepath.Base(versionDir), "snappy")
		if target, err := filepath.EvalSymlinks(staged); err != nil || target != resolved {
			continue
		}
		link := filepath.Join(prefix, "bin", "snappy")
		if target, err := filepath.EvalSymlinks(link); err == nil && target == resolved {
			return link, nil
		}
	}
	return resolved, nil
}

func caskPrefix(path string) string {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	caskroom := filepath.Dir(filepath.Dir(dir))
	if filepath.Base(caskroom) == "Caskroom" {
		return filepath.Dir(caskroom)
	}
	return ""
}

// domainTarget returns the launchctl domain-target for the current user,
// e.g., "gui/502".
func domainTarget() string {
	return fmt.Sprintf("gui/%d", os.Getuid())
}

// serviceTarget returns the launchctl service-target for the given label,
// e.g., "gui/502/com.cboone.snappy".
func serviceTarget(label string) string {
	return domainTarget() + "/" + label
}

// Install writes the plist file and loads it via launchctl bootstrap.
// If the agent is already loaded, it is unloaded first.
func Install(cfg PlistConfig) error {
	plistPath, err := PlistPath(cfg.Label)
	if err != nil {
		return err
	}

	plistBytes, err := GeneratePlist(cfg)
	if err != nil {
		return err
	}

	launchAgentsDir := filepath.Dir(plistPath)
	if err := os.MkdirAll(launchAgentsDir, 0o755); err != nil {
		return fmt.Errorf("creating LaunchAgents directory: %w", err)
	}

	if err := os.MkdirAll(cfg.LogDir, 0o755); err != nil {
		return fmt.Errorf("creating log directory: %w", err)
	}

	if err := os.WriteFile(plistPath, plistBytes, 0o644); err != nil {
		return fmt.Errorf("writing plist: %w", err)
	}

	// Best-effort unload of any existing agent. If this fails because the
	// service is not loaded, that is fine. Other bootout failures are
	// silently ignored here; the bootstrap retry below only fires when
	// launchctl reports the service is already bootstrapped/loaded.
	_ = bootout(cfg.Label, plistPath)

	out, err := runBootstrap(domainTarget(), plistPath)
	if err == nil {
		return nil
	}

	outStr := strings.TrimSpace(string(out))
	if !isAlreadyBootstrappedError(outStr) {
		return fmt.Errorf("launchctl bootstrap: %s (%w)", outStr, err)
	}

	// Service is already registered in the domain. It may be disabled, which
	// prevents bootout from working. Enable it first (best-effort), then
	// retry bootout.
	//nolint:gosec // arguments are controlled
	bestEffortEnable := exec.Command("launchctl", "enable", serviceTarget(cfg.Label))
	enableOut, enableErr := bestEffortEnable.CombinedOutput()

	if bootoutErr := bootout(cfg.Label, plistPath); bootoutErr != nil {
		enableDetail := ""
		if enableErr != nil {
			enableDetail = fmt.Sprintf(", enable failed: %s (%v)",
				strings.TrimSpace(string(enableOut)), enableErr)
		}
		return fmt.Errorf(
			"launchctl bootstrap: service already bootstrapped and bootout failed: %v (original: %s%s, %w)",
			bootoutErr, outStr, enableDetail, err,
		)
	}

	// Ensure the service is enabled before re-bootstrapping. The best-effort
	// enable above may have succeeded, but if bootout cleared the state, we
	// need to enable again.
	//nolint:gosec // arguments are controlled
	enableCmd := exec.Command("launchctl", "enable", serviceTarget(cfg.Label))
	reEnableOut, reEnableErr := enableCmd.CombinedOutput()
	if reEnableErr != nil {
		return fmt.Errorf("launchctl enable: %s (%w)",
			strings.TrimSpace(string(reEnableOut)), reEnableErr)
	}

	retryOut, retryErr := runBootstrap(domainTarget(), plistPath)
	if retryErr != nil {
		return fmt.Errorf("launchctl bootstrap (after bootout retry): %s (%w)",
			strings.TrimSpace(string(retryOut)), retryErr)
	}

	return nil
}

// Uninstall unloads the agent and removes the plist file.
func Uninstall(label string) error {
	plistPath, err := PlistPath(label)
	if err != nil {
		return err
	}

	if err := bootout(label, plistPath); err != nil {
		return err
	}

	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing plist: %w", err)
	}

	return nil
}

// Start enables the agent and sends a kickstart signal. The enable step
// reverses a prior disable so that KeepAlive and RunAtLoad take effect again.
// If the service was unloaded from the domain (common after disable + kill),
// Start falls back to bootstrap to re-register it.
func Start(label string) error {
	target := serviceTarget(label)

	out, err := runLaunchctl("enable", target)
	if err != nil {
		return fmt.Errorf("launchctl enable: %s (%w)", strings.TrimSpace(string(out)), err)
	}

	kickOut, kickErr := runLaunchctl("kickstart", target)
	if kickErr == nil {
		return nil
	}

	// After disable + kill, launchd may unload the service from the domain.
	// Kickstart fails with "Could not find service" in that case. Fall back
	// to bootstrap which re-registers the plist and starts the process
	// (RunAtLoad is true).
	if !isNotLoadedError(strings.TrimSpace(string(kickOut))) {
		return fmt.Errorf("launchctl kickstart: %s (%w)", strings.TrimSpace(string(kickOut)), kickErr)
	}

	plistPath, err := PlistPath(label)
	if err != nil {
		return err
	}

	out, err = runBootstrap(domainTarget(), plistPath)
	if err != nil {
		return fmt.Errorf("launchctl bootstrap: %s (%w)", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// Stop unloads the agent from the launchd domain via bootout (the inverse of
// the bootstrap used by Start). Bootout stops the running process and removes
// the service registration, which definitively prevents KeepAlive respawn.
// A disable is applied first so the service stays suppressed if something
// re-bootstraps it before the next explicit Start.
func Stop(label string) error {
	target := serviceTarget(label)

	out, err := runLaunchctl("disable", target)
	if err != nil {
		return fmt.Errorf("launchctl disable: %s (%w)", strings.TrimSpace(string(out)), err)
	}

	plistPath, err := PlistPath(label)
	if err != nil {
		return err
	}
	return bootout(label, plistPath)
}

// Status queries launchctl for the current state of the agent.
func Status(label string) (*Info, error) {
	plistPath, err := PlistPath(label)
	if err != nil {
		return nil, err
	}

	st := &Info{
		Label:     label,
		PlistPath: plistPath,
	}

	// Check if plist file exists.
	if _, err := os.Stat(plistPath); err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return nil, fmt.Errorf("checking plist: %w", err)
	}
	st.Installed = true

	// Read binary path from the plist (best effort).
	st.BinaryPath = readBinaryFromPlist(plistPath)

	// Query launchctl for the running state.
	//nolint:gosec // arguments are controlled
	cmd := exec.Command("launchctl", "print", serviceTarget(label))
	out, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(out))
	if err != nil {
		// Not loaded or not running is not an error for status;
		// launchctl returns non-zero when the service isn't registered.
		if isNotLoadedError(outStr) {
			return st, nil
		}
		return nil, fmt.Errorf("launchctl print: %s (%w)", outStr, err)
	}

	st.Running, st.PID = parseRuntimeFromPrint(outStr)

	return st, nil
}

// bootout unloads the agent. Returns nil if the agent was not loaded.
func bootout(label, plistPath string) error {
	// Try the modern service-target approach first.
	out, err := runLaunchctl("bootout", serviceTarget(label))
	if err == nil {
		return nil
	}

	outStr := strings.TrimSpace(string(out))

	// If service-target bootout failed, try the legacy domain-target + plist path
	// approach, which works in some macOS versions where the service isn't
	// registered in the expected domain.
	if _, statErr := os.Stat(plistPath); statErr == nil {
		legacyOut, legacyErr := runLaunchctl("bootout", domainTarget(), plistPath)
		if legacyErr == nil {
			return nil
		}
		outStr = strings.TrimSpace(string(legacyOut))
		err = legacyErr
	}

	// Last resort: try the deprecated "launchctl unload" command. This handles
	// services loaded via "launchctl load" or stuck in a disabled state where
	// bootout refuses to act (exit 125). The unload subcommand is deprecated
	// since macOS 10.10 but remains functional.
	if _, statErr := os.Stat(plistPath); statErr == nil {
		unloadOut, unloadErr := runLaunchctl("unload", plistPath)
		if unloadErr == nil {
			return nil
		}
		outStr = strings.TrimSpace(string(unloadOut))
		err = unloadErr
	}

	// "No such process" or "Could not find service" means it wasn't loaded.
	if isNotLoadedError(outStr) {
		return nil
	}

	return fmt.Errorf("launchctl bootout: %s (%w)", outStr, err)
}

// runBootstrap calls launchctl bootstrap and returns the combined output and error.
func runBootstrap(domain, plistPath string) ([]byte, error) {
	return runLaunchctl("bootstrap", domain, plistPath)
}

// isNotLoadedError checks if a launchctl error message indicates the service
// simply wasn't loaded (not a real error for our purposes).
func isNotLoadedError(output string) bool {
	lower := strings.ToLower(output)
	return strings.Contains(lower, "no such process") ||
		strings.Contains(lower, "could not find service")
}

// isAlreadyBootstrappedError checks if a launchctl bootstrap error indicates
// the service is already registered in the domain.
func isAlreadyBootstrappedError(output string) bool {
	return isDomainNotSupportedError(output) ||
		strings.Contains(strings.ToLower(output), "service is already loaded")
}

// isDomainNotSupportedError checks if a launchctl error contains the
// "domain does not support specified action" message (exit 125). This error
// appears in both bootstrap (service already registered) and bootout (service
// is disabled and cannot be unloaded) contexts.
func isDomainNotSupportedError(output string) bool {
	return strings.Contains(strings.ToLower(output), "domain does not support specified action")
}

// parsePIDFromPrint extracts the PID from `launchctl print` output.
// The line looks like: "pid = 12345" or "pid = -" (not running).
func parsePIDFromPrint(output string) int {
	for line := range strings.SplitSeq(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if pidStr, ok := strings.CutPrefix(trimmed, "pid = "); ok {
			if pid, err := strconv.Atoi(pidStr); err == nil {
				return pid
			}
		}
	}
	return 0
}

// parseRuntimeFromPrint extracts runtime state from `launchctl print` output.
func parseRuntimeFromPrint(output string) (running bool, pid int) {
	pid = parsePIDFromPrint(output)
	return pid > 0, pid
}

// launchdPlist is the subset of a launchd plist we need for reading back
// the binary path and log path.
type launchdPlist struct {
	ProgramArguments []string `plist:"ProgramArguments"`
	StandardOutPath  string   `plist:"StandardOutPath"`
}

// readBinaryFromPlist reads the first ProgramArguments string from a plist
// file using proper plist parsing.
func readBinaryFromPlist(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var pl launchdPlist
	if _, err := plist.Unmarshal(data, &pl); err != nil {
		return ""
	}
	if len(pl.ProgramArguments) == 0 {
		return ""
	}
	return pl.ProgramArguments[0]
}

// LogPath returns the path to the service's stdout/stderr log file.
func LogPath(logDir string) string {
	return filepath.Join(logDir, "snappy-service.log")
}

// ReadLogPathFromPlist reads the StandardOutPath from an installed plist file.
// Returns an empty string if the file cannot be read or parsed.
func ReadLogPathFromPlist(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var pl launchdPlist
	if _, err := plist.Unmarshal(data, &pl); err != nil {
		return ""
	}
	return pl.StandardOutPath
}

// ErrNotInstalled is returned when a service operation requires an installed
// agent but none is found.
var ErrNotInstalled = errors.New("snappy service is not installed")
