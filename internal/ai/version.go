package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// MinOllamaVersion is the oldest system Ollama the app works with. It is set
// by the newest feature the app relies on:
//   - /api/chat with options.num_ctx and keep_alive, and /api/embed: 0.3.x
//   - JSON-schema structured outputs for study tools ("format"): 0.5.0
//   - gemma3 in the model catalog: 0.6.0
//   - the qwen3 family (default recommendations and the Socratic model):
//     0.6.7, the first release that runs qwen3.
//
// The bundled Ollama (bundledOllamaVersion) is far newer and always passes.
const MinOllamaVersion = "0.6.7"

const versionProbeTimeout = 2 * time.Second

// OllamaVersionStatus describes the system Ollama the app reused. Checked is
// false when the app started its own Ollama or the version could not be read;
// the UI then shows nothing.
type OllamaVersionStatus struct {
	Checked  bool   `json:"checked"`
	Version  string `json:"version"`
	Minimum  string `json:"minimum"`
	Outdated bool   `json:"outdated"`
}

// VersionStatus returns the result of the version check made when the app
// reused a running Ollama.
func (r *Runtime) VersionStatus() OllamaVersionStatus {
	if r == nil {
		return OllamaVersionStatus{Minimum: MinOllamaVersion}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	status := r.version
	status.Minimum = MinOllamaVersion
	return status
}

// checkSystemVersion reads /api/version from a reused Ollama and records
// whether it is older than MinOllamaVersion. A failure is only logged.
func (r *Runtime) checkSystemVersion(ctx context.Context, healthURL string) {
	version, err := readOllamaVersion(ctx, r.cfg.HTTPClient, healthURL)
	status := OllamaVersionStatus{Minimum: MinOllamaVersion}
	if err != nil {
		r.logger.Warn("ollama version unreadable", "err", err)
	} else if isDevBuildVersion(version) {
		r.logger.Info("ollama built from source, version not checked", "version", version)
	} else if outdated, ok := versionOlder(version, MinOllamaVersion); !ok {
		r.logger.Warn("ollama version unparsable", "version", version)
	} else {
		status = OllamaVersionStatus{Checked: true, Version: version, Minimum: MinOllamaVersion, Outdated: outdated}
		if outdated {
			r.logger.Warn("system ollama is older than supported", "version", version, "minimum", MinOllamaVersion)
		}
	}
	r.mu.Lock()
	r.version = status
	notify := r.onOutdated
	announce := status.Outdated && notify != nil && status.Version != r.announced
	if announce {
		r.announced = status.Version
	}
	r.mu.Unlock()
	if announce {
		notify(status)
	}
}

// SetOutdatedHook sets the function told when a reused Ollama is older than
// MinOllamaVersion. It is called once per outdated version found, from any
// start, never while holding the runtime lock.
func (r *Runtime) SetOutdatedHook(hook func(OllamaVersionStatus)) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.onOutdated = hook
	r.mu.Unlock()
}

func readOllamaVersion(ctx context.Context, client *http.Client, healthURL string) (string, error) {
	versionURL, err := validateLocalHTTPPath(strings.Replace(healthURL, "/api/tags", "/api/version", 1), "/api/version")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, versionProbeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
	if err != nil {
		return "", err
	}
	client, cleanup := withoutRedirects(client)
	defer cleanup()
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("version status %d", resp.StatusCode)
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&body); err != nil {
		return "", fmt.Errorf("decode version: %w", err)
	}
	if strings.TrimSpace(body.Version) == "" {
		return "", fmt.Errorf("empty version")
	}
	return strings.TrimSpace(body.Version), nil
}

// isDevBuildVersion reports the 0.0.0 an Ollama built from source answers
// with; its real version is unknown, so it is not called outdated.
func isDevBuildVersion(version string) bool {
	v, ok := parseSemver(version)
	return ok && v.parts == [3]int{}
}

type semver struct {
	parts      [3]int
	prerelease bool
}

// parseSemver reads "0.6.7", "v0.34.0" or "0.5.7-rc1". A pre-release sorts
// before its release, as in semver.
func parseSemver(raw string) (semver, bool) {
	text := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	var v semver
	if i := strings.IndexAny(text, "-+"); i >= 0 {
		v.prerelease = text[i] == '-'
		text = text[:i]
	}
	fields := strings.Split(text, ".")
	if len(fields) < 2 || len(fields) > 3 {
		return semver{}, false
	}
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 {
			return semver{}, false
		}
		v.parts[i] = n
	}
	return v, true
}

// versionOlder reports whether version is older than minimum; ok is false
// when either cannot be parsed.
func versionOlder(version, minimum string) (older, ok bool) {
	v, okV := parseSemver(version)
	m, okM := parseSemver(minimum)
	if !okV || !okM {
		return false, false
	}
	for i := range v.parts {
		if v.parts[i] != m.parts[i] {
			return v.parts[i] < m.parts[i], true
		}
	}
	return v.prerelease && !m.prerelease, true
}
