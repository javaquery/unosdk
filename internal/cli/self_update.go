package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const latestReleaseURL = "https://api.github.com/repos/javaquery/unosdk/releases/latest"

type releaseInfo struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

type updateCache struct {
	LatestVersion string `json:"latest_version"`
}

func cachePath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "unosdk", "update-check.json"), nil
}

func fetchLatestRelease() (*releaseInfo, error) {
	req, err := http.NewRequest(http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "unosdk")
	req.Header.Set("Accept", "application/vnd.github+json")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned %s", resp.Status)
	}
	var release releaseInfo
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}
	if release.TagName == "" {
		return nil, errors.New("latest release has no tag")
	}
	return &release, nil
}

func readCachedVersion() string {
	path, err := cachePath()
	if err != nil {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var cache updateCache
	if json.Unmarshal(b, &cache) != nil {
		return ""
	}
	return cache.LatestVersion
}

func writeCachedVersion(v string) {
	path, err := cachePath()
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	b, err := json.Marshal(updateCache{LatestVersion: v})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, b, 0600)
}

func checkForUnoSDKUpdate(cmd *cobra.Command) {
	latest := readCachedVersion()
	if latest == "" {
		if release, err := fetchLatestRelease(); err == nil {
			latest = release.TagName
			writeCachedVersion(latest)
		}
	}
	if latest != "" && version != "" && version != "dev" && compareReleaseVersions(latest, version) > 0 && !isQuiet(cmd) {
		fmt.Fprintf(os.Stderr, "Update available: unosdk %s (current: %s). Run `unosdk self-update` to install it.\n", latest, version)
	}
}

func isQuiet(cmd *cobra.Command) bool {
	quiet, _ := cmd.Flags().GetBool("quiet")
	if !quiet {
		quiet, _ = cmd.InheritedFlags().GetBool("quiet")
	}
	return quiet
}

func compareReleaseVersions(a, b string) int {
	parts := func(s string) []int {
		s = strings.TrimLeft(s, "vV")
		out := []int{}
		for _, p := range strings.Split(s, ".") {
			var n int
			for _, r := range p {
				if r < '0' || r > '9' {
					break
				}
				n = n*10 + int(r-'0')
			}
			out = append(out, n)
		}
		return out
	}
	x, y := parts(a), parts(b)
	for i := 0; i < len(x) || i < len(y); i++ {
		var m, n int
		if i < len(x) {
			m = x[i]
		}
		if i < len(y) {
			n = y[i]
		}
		if m > n {
			return 1
		}
		if m < n {
			return -1
		}
	}
	return 0
}

func updateUnoSDK() error {
	if runtime.GOOS != "windows" {
		return errors.New("automatic UnoSDK updates are currently supported on Windows only")
	}
	release, err := fetchLatestRelease()
	if err != nil {
		return fmt.Errorf("check latest release: %w", err)
	}
	if version != "" && compareReleaseVersions(release.TagName, version) <= 0 {
		fmt.Printf("unosdk %s is already up to date.\n", version)
		writeCachedVersion(release.TagName)
		return nil
	}
	assetURL := ""
	for _, asset := range release.Assets {
		name := strings.ToLower(asset.Name)
		if runtime.GOARCH == "amd64" && (name == "unosdk-amd64.exe" || name == "unosdk.exe") {
			assetURL = asset.URL
			break
		}
		if runtime.GOARCH == "386" && name == "unosdk-386.exe" {
			assetURL = asset.URL
			break
		}
		if runtime.GOARCH == "arm64" && name == "unosdk-arm64.exe" {
			assetURL = asset.URL
			break
		}
	}
	if assetURL == "" {
		return fmt.Errorf("release %s has no binary for Windows %s", release.TagName, runtime.GOARCH)
	}
	resp, err := (&http.Client{Timeout: 2 * time.Minute}).Get(assetURL)
	if err != nil {
		return fmt.Errorf("download release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download release: GitHub returned %s", resp.Status)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	newExe := exe + ".update"
	f, err := os.Create(newExe)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(newExe)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(newExe)
		return closeErr
	}
	if err := scheduleWindowsReplacement(exe, newExe); err != nil {
		_ = os.Remove(newExe)
		return err
	}
	writeCachedVersion(release.TagName)
	fmt.Printf("Downloaded unosdk %s. It will replace the current binary as this command exits.\n", release.TagName)
	return nil
}

func scheduleWindowsReplacement(exe, newExe string) error {
	// cmd.exe waits for this process to exit before replacing its executable.
	command := fmt.Sprintf(`Start-Sleep -Seconds 2; Move-Item -LiteralPath '%s' -Destination '%s' -Force`, strings.ReplaceAll(newExe, "'", "''"), strings.ReplaceAll(exe, "'", "''"))
	process := exec.Command("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", command)
	return process.Start()
}
