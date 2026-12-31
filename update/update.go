// Package update lets the Mac app replace itself with the latest GitHub
// release. It is the app's only network code, and it runs only when the user
// asks for it: it reads the public release list of jamalxcode/led-cap and
// downloads the Mac zip from there. Nothing about the user or the cap is sent.
package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// LatestURL is GitHub's description of the newest release.
	LatestURL = "https://api.github.com/repos/jamalxcode/led-cap/releases/latest"
	// DownloadPrefix is the only place a download may come from.
	DownloadPrefix = "https://github.com/jamalxcode/led-cap/releases/download/"
	// ZipName is the Mac app asset; SumName holds its SHA-256.
	ZipName  = "LEDCap-mac.zip"
	SumName  = "LEDCap-mac.zip.sha256"
	BundleID = "com.jamalxcode.ledcap"
	AppName  = "LED Cap.app"
	maxZip   = 200 << 20
)

// Release is the newest published version.
type Release struct {
	Version string // "1.2.0"
	Notes   string
	ZipURL  string
	SumURL  string
}

// Checker talks to GitHub. The zero value uses the real addresses.
type Checker struct {
	Client    *http.Client
	LatestURL string
	Prefix    string
}

func (c *Checker) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 5 * time.Minute}
}

func (c *Checker) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "led-cap-updater")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("download is too large")
	}
	return b, nil
}

// Latest asks GitHub for the newest release.
func (c *Checker) Latest(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	url, prefix := c.LatestURL, c.Prefix
	if url == "" {
		url = LatestURL
	}
	if prefix == "" {
		prefix = DownloadPrefix
	}
	b, err := c.get(ctx, url, 1<<20)
	if err != nil {
		return Release{}, fmt.Errorf("checking for updates: %w", err)
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return Release{}, fmt.Errorf("checking for updates: %w", err)
	}
	rel := Release{Version: strings.TrimPrefix(r.Tag, "v"), Notes: r.Body}
	if _, ok := parse(rel.Version); !ok {
		return Release{}, fmt.Errorf("the latest release has an odd version %q", r.Tag)
	}
	for _, a := range r.Assets {
		if !strings.HasPrefix(a.URL, prefix) {
			continue
		}
		switch a.Name {
		case ZipName:
			rel.ZipURL = a.URL
		case SumName:
			rel.SumURL = a.URL
		}
	}
	return rel, nil
}

// Download fetches the zip, checks it against the published SHA-256 and
// saves it in dir.
func (c *Checker) Download(ctx context.Context, rel Release, dir string) (string, error) {
	if rel.ZipURL == "" || rel.SumURL == "" {
		return "", fmt.Errorf("release %s has no Mac download yet", rel.Version)
	}
	sum, err := c.get(ctx, rel.SumURL, 4096)
	if err != nil {
		return "", fmt.Errorf("downloading the checksum: %w", err)
	}
	want := strings.ToLower(strings.Fields(string(sum) + " x")[0])
	if len(want) != 64 {
		return "", errors.New("the published checksum is malformed")
	}
	zip, err := c.get(ctx, rel.ZipURL, maxZip)
	if err != nil {
		return "", fmt.Errorf("downloading the update: %w", err)
	}
	got := sha256.Sum256(zip)
	if hex.EncodeToString(got[:]) != want {
		return "", errors.New("the download doesn't match its published checksum, so it was not installed")
	}
	p := filepath.Join(dir, ZipName)
	if err := os.WriteFile(p, zip, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

// Newer reports whether version a is newer than b. A b that isn't a version
// (a development build) is never updated.
func Newer(a, b string) bool {
	va, ok1 := parse(strings.TrimPrefix(a, "v"))
	vb, ok2 := parse(strings.TrimPrefix(b, "v"))
	if !ok1 || !ok2 {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(v, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// BundlePath returns the .app bundle the running program lives in.
func BundlePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe))) // X.app/Contents/MacOS/ledcap
	if filepath.Ext(app) != ".app" || filepath.Base(filepath.Dir(exe)) != "MacOS" {
		return "", errors.New("this copy isn't running from LED Cap.app, so it can't update itself")
	}
	return app, nil
}

// Install unpacks zipPath and puts the app inside it at appPath, keeping the
// old one until the new one is in place. It returns where the new app
// was unpacked if it could not be moved into place (so the user can drag it).
func Install(zipPath, appPath string) (unpacked string, err error) {
	parent := filepath.Dir(appPath)
	stage, err := os.MkdirTemp(parent, ".ledcap-update-")
	if err != nil {
		// No permission next to the app: unpack beside the download instead.
		stage, err = os.MkdirTemp(filepath.Dir(zipPath), "unpacked-")
		if err != nil {
			return "", err
		}
	}
	if out, err := exec.Command("/usr/bin/ditto", "-x", "-k", zipPath, stage).CombinedOutput(); err != nil {
		os.RemoveAll(stage)
		return "", fmt.Errorf("unpacking: %v %s", err, bytes.TrimSpace(out))
	}
	newApp := filepath.Join(stage, AppName)
	if err := Check(newApp); err != nil {
		os.RemoveAll(stage)
		return "", err
	}
	if filepath.Dir(stage) != parent {
		return newApp, fmt.Errorf("can't write to %s", parent)
	}
	old := filepath.Join(stage, "old.app")
	if err := os.Rename(appPath, old); err != nil {
		return newApp, fmt.Errorf("moving the old app aside: %w", err)
	}
	if err := os.Rename(newApp, appPath); err != nil {
		os.Rename(old, appPath) // put the old one back
		return newApp, fmt.Errorf("moving the new app into place: %w", err)
	}
	os.RemoveAll(stage)
	return "", nil
}

// Check makes sure app is an intact, signed LED Cap bundle.
func Check(app string) error {
	plist, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if err != nil {
		return errors.New("the download doesn't contain LED Cap.app")
	}
	if !bytes.Contains(plist, []byte("<string>"+BundleID+"</string>")) {
		return errors.New("the download isn't LED Cap")
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", app).CombinedOutput(); err != nil {
		return fmt.Errorf("the new app's signature is broken: %s", bytes.TrimSpace(out))
	}
	return nil
}

// Relaunch opens app a moment after this process quits.
func Relaunch(app string) error {
	cmd := exec.Command("/bin/sh", "-c", `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done; open "$0"`, app, strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}
