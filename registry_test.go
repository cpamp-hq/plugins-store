package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

const (
	installTypeGitHubRelease = "github-release"
	installTypeDirect        = "direct"
	officialGitHubOrg        = "cpamp-hq"
)

var (
	pluginIDPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	pluginVersionPattern = regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]*$`)
	sha256HexPattern     = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	localeKeyPattern     = regexp.MustCompile(`^[A-Za-z]{2,8}(?:-[A-Za-z0-9]{1,8})*$`)
	githubOwnerPattern   = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	githubRepoPattern    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

var allowedAdaptedTiers = map[string]struct{}{
	"native":     {},
	"compatible": {},
}

var allowedAdaptedCapabilities = map[string]struct{}{
	"manifest-v1":          {},
	"host-bridge-v1":       {},
	"native-kit":           {},
	"drawer-tabs":          {},
	"oauth-grid":           {},
	"dark-logo":            {},
	"same-origin-verified": {},
}

var nativeTierRequiredCapabilities = map[string]struct{}{
	"manifest-v1":    {},
	"host-bridge-v1": {},
	"native-kit":     {},
}

type registryDocument struct {
	SchemaVersion int              `json:"schema_version"`
	Plugins       []registryPlugin `json:"plugins"`
}

type registryPlugin struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Description  string                     `json:"description"`
	Author       string                     `json:"author"`
	Version      string                     `json:"version,omitempty"`
	Versions     []registryPluginVersion    `json:"versions,omitempty"`
	Repository   string                     `json:"repository,omitempty"`
	Logo         string                     `json:"logo,omitempty"`
	Homepage     string                     `json:"homepage,omitempty"`
	License      string                     `json:"license,omitempty"`
	Tags         []string                   `json:"tags,omitempty"`
	Locales      map[string]json.RawMessage `json:"locales,omitempty"`
	Install      registryInstallPlan        `json:"install,omitempty"`
	AuthRequired bool                       `json:"auth_required,omitempty"`
}

type registryPluginVersion struct {
	Version string              `json:"version"`
	Install registryInstallPlan `json:"install,omitempty"`
}

type registryInstallPlan struct {
	Type      string             `json:"type,omitempty"`
	Artifacts []registryArtifact `json:"artifacts,omitempty"`
}

type registryArtifact struct {
	GOOS   string `json:"goos,omitempty"`
	GOARCH string `json:"goarch,omitempty"`
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	Size   int64  `json:"size,omitempty"`
}

type adaptedDocument struct {
	SchemaVersion int            `json:"schema_version"`
	Plugins       []adaptedEntry `json:"plugins"`
}

type adaptedEntry struct {
	ID              string   `json:"id"`
	Repository      string   `json:"repository"`
	Tier            string   `json:"tier"`
	Capabilities    []string `json:"capabilities"`
	VerifiedVersion string   `json:"verified_version"`
	MinCPAMPVersion string   `json:"min_cpamp_version"`
	MinCPAVersion   string   `json:"min_cpa_version"`
	VerifiedAt      string   `json:"verified_at"`
	Notes           string   `json:"notes,omitempty"`
}

func validateRegistry(raw []byte, requireOfficialOrg bool) (registryDocument, error) {
	var document registryDocument
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&document); err != nil {
		return document, fmt.Errorf("decode registry: %w", err)
	}
	if document.SchemaVersion != 1 && document.SchemaVersion != 2 {
		return document, fmt.Errorf("unsupported schema_version %d", document.SchemaVersion)
	}
	if document.Plugins == nil {
		return document, fmt.Errorf("plugins must be a JSON array, not null")
	}
	seen := make(map[string]struct{}, len(document.Plugins))
	for index, plugin := range document.Plugins {
		if document.SchemaVersion == 1 && pluginInstallType(plugin) == installTypeDirect {
			return document, fmt.Errorf("plugins[%d]: direct install requires schema_version 2", index)
		}
		if err := validatePlugin(plugin, requireOfficialOrg); err != nil {
			return document, fmt.Errorf("plugins[%d]: %w", index, err)
		}
		id := strings.TrimSpace(plugin.ID)
		if _, exists := seen[id]; exists {
			return document, fmt.Errorf("plugins[%d]: duplicate plugin id %q", index, id)
		}
		seen[id] = struct{}{}
	}
	return document, nil
}

func pluginInstallType(plugin registryPlugin) string {
	if installType := strings.ToLower(strings.TrimSpace(plugin.Install.Type)); installType != "" {
		return installType
	}
	return installTypeGitHubRelease
}

func validatePlugin(plugin registryPlugin, requireOfficialOrg bool) error {
	installType := pluginInstallType(plugin)
	required := map[string]string{
		"id":          plugin.ID,
		"name":        plugin.Name,
		"description": plugin.Description,
		"author":      plugin.Author,
	}
	if installType == installTypeGitHubRelease {
		required["repository"] = plugin.Repository
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("missing required field %s", field)
		}
	}
	if !pluginIDPattern.MatchString(strings.TrimSpace(plugin.ID)) {
		return fmt.Errorf("invalid id %q", plugin.ID)
	}
	if version := strings.TrimSpace(plugin.Version); version != "" {
		if err := validateVersionString(version); err != nil {
			return fmt.Errorf("invalid version %q: %w", plugin.Version, err)
		}
	}
	if strings.TrimSpace(plugin.Logo) != "" {
		if err := validateHTTPURL(plugin.Logo, true); err != nil {
			return fmt.Errorf("invalid logo URL: %w", err)
		}
	}
	if strings.TrimSpace(plugin.Homepage) != "" {
		if err := validateHTTPURL(plugin.Homepage, true); err != nil {
			return fmt.Errorf("invalid homepage URL: %w", err)
		}
	}
	for locale := range plugin.Locales {
		if !localeKeyPattern.MatchString(locale) {
			return fmt.Errorf("invalid locale key %q", locale)
		}
	}
	if plugin.AuthRequired {
		return fmt.Errorf("auth_required must be false for public CPAMP Plugins Store entries (auth_required indicates download source credentials, not runtime plugin OAuth)")
	}

	switch installType {
	case installTypeGitHubRelease:
		owner, _, err := parseGitHubRepository(plugin.Repository)
		if err != nil {
			return err
		}
		if requireOfficialOrg && !strings.EqualFold(owner, officialGitHubOrg) {
			return fmt.Errorf("official.json entry repository owner must be %q, got %q", officialGitHubOrg, owner)
		}
	case installTypeDirect:
		if strings.TrimSpace(plugin.Version) == "" {
			return fmt.Errorf("direct install requires version")
		}
		if err := validateDirectInstallPlan(plugin.Install); err != nil {
			return err
		}
		if strings.TrimSpace(plugin.Repository) != "" {
			owner, _, err := parseGitHubRepository(plugin.Repository)
			if err != nil {
				return err
			}
			if requireOfficialOrg && !strings.EqualFold(owner, officialGitHubOrg) {
				return fmt.Errorf("official.json entry repository owner must be %q, got %q", officialGitHubOrg, owner)
			}
		} else if requireOfficialOrg {
			return fmt.Errorf("official.json entry requires repository under %q", officialGitHubOrg)
		}
		if err := validateDirectVersions(plugin.Versions); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported install type %q", plugin.Install.Type)
	}
	return nil
}

func validateDirectInstallPlan(plan registryInstallPlan) error {
	if len(plan.Artifacts) == 0 {
		return fmt.Errorf("direct install requires at least one artifact")
	}
	seenPlatforms := make(map[string]struct{}, len(plan.Artifacts))
	for i, artifact := range plan.Artifacts {
		goos := strings.ToLower(strings.TrimSpace(artifact.GOOS))
		goarch := strings.ToLower(strings.TrimSpace(artifact.GOARCH))
		if goos == "" || goarch == "" {
			return fmt.Errorf("artifacts[%d]: goos and goarch are required", i)
		}
		platformKey := goos + "/" + goarch
		if _, exists := seenPlatforms[platformKey]; exists {
			return fmt.Errorf("artifacts[%d]: duplicate platform %q", i, platformKey)
		}
		seenPlatforms[platformKey] = struct{}{}
		if err := validateHTTPURL(artifact.URL, true); err != nil {
			return fmt.Errorf("artifacts[%d]: invalid url: %w", i, err)
		}
		if !sha256HexPattern.MatchString(strings.TrimSpace(artifact.SHA256)) {
			return fmt.Errorf("artifacts[%d]: invalid sha256 %q", i, artifact.SHA256)
		}
	}
	return nil
}

func validateDirectVersions(versions []registryPluginVersion) error {
	seen := make(map[string]struct{}, len(versions))
	for i, v := range versions {
		ver := strings.TrimSpace(v.Version)
		if err := validateVersionString(ver); err != nil {
			return fmt.Errorf("versions[%d]: invalid version %q: %w", i, v.Version, err)
		}
		if _, exists := seen[ver]; exists {
			return fmt.Errorf("versions[%d]: duplicate version %q", i, ver)
		}
		seen[ver] = struct{}{}
		if t := strings.ToLower(strings.TrimSpace(v.Install.Type)); t != "" && t != installTypeDirect {
			return fmt.Errorf("versions[%d]: install type %q does not match direct", i, t)
		}
		if err := validateDirectInstallPlan(v.Install); err != nil {
			return fmt.Errorf("versions[%d]: %w", i, err)
		}
	}
	return nil
}

func validateVersionString(version string) error {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		return fmt.Errorf("version is required")
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "v") || !pluginVersionPattern.MatchString(trimmed) {
		return fmt.Errorf("must match ^[0-9][0-9A-Za-z.+-]*$ without leading v")
	}
	return nil
}

func parseGitHubRepository(repository string) (string, string, error) {
	trimmed := strings.TrimSpace(repository)
	if trimmed == "" || strings.Contains(trimmed, "\\") || strings.Contains(trimmed, "..") {
		return "", "", fmt.Errorf("repository must be https://github.com/{owner}/{repo}")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", "", fmt.Errorf("invalid repository URL: %w", err)
	}
	if parsed.Scheme != "https" ||
		parsed.Host != "github.com" ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", "", fmt.Errorf("repository must be https://github.com/{owner}/{repo}")
	}
	if strings.HasPrefix(parsed.EscapedPath(), "//") || strings.HasSuffix(parsed.EscapedPath(), "/") {
		return "", "", fmt.Errorf("repository must be https://github.com/{owner}/{repo}")
	}
	segments := strings.Split(strings.TrimPrefix(parsed.EscapedPath(), "/"), "/")
	if len(segments) != 2 || segments[0] == "" || segments[1] == "" {
		return "", "", fmt.Errorf("repository must be https://github.com/{owner}/{repo}")
	}
	owner, err := url.PathUnescape(segments[0])
	if err != nil || !githubOwnerPattern.MatchString(owner) {
		return "", "", fmt.Errorf("invalid GitHub owner %q", segments[0])
	}
	repo, err := url.PathUnescape(segments[1])
	if err != nil || strings.HasSuffix(strings.ToLower(repo), ".git") || !githubRepoPattern.MatchString(repo) || repo == "." || repo == ".." {
		return "", "", fmt.Errorf("invalid GitHub repository %q", segments[1])
	}
	return owner, repo, nil
}

func canonicalGitHubRepository(repository string) (string, error) {
	owner, repo, err := parseGitHubRepository(repository)
	if err != nil {
		return "", err
	}
	return strings.ToLower("https://github.com/" + owner + "/" + repo), nil
}

func validateHTTPURL(raw string, requireHTTPS bool) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n\\") {
		return fmt.Errorf("malformed URL")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return err
	}
	if parsed.Host == "" || parsed.User != nil {
		return fmt.Errorf("URL must include host and no userinfo")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if requireHTTPS {
		if scheme != "https" {
			return fmt.Errorf("URL scheme must be https, got %q", parsed.Scheme)
		}
	} else if scheme != "https" && scheme != "http" {
		return fmt.Errorf("URL scheme must be http or https, got %q", parsed.Scheme)
	}
	return nil
}

func validateAdapted(raw []byte, registryReposByID map[string]string) (adaptedDocument, error) {
	var doc adaptedDocument
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return doc, fmt.Errorf("decode adapted.json: %w", err)
	}
	if doc.SchemaVersion != 1 {
		return doc, fmt.Errorf("unsupported adapted schema_version %d, want 1", doc.SchemaVersion)
	}
	if doc.Plugins == nil {
		return doc, fmt.Errorf("adapted.json plugins must be a JSON array, not null")
	}
	seenIDs := make(map[string]struct{}, len(doc.Plugins))
	for i, entry := range doc.Plugins {
		id := strings.TrimSpace(entry.ID)
		if !pluginIDPattern.MatchString(id) {
			return doc, fmt.Errorf("plugins[%d]: invalid id %q", i, entry.ID)
		}
		if _, exists := seenIDs[id]; exists {
			return doc, fmt.Errorf("plugins[%d]: duplicate adapted plugin id %q", i, id)
		}
		seenIDs[id] = struct{}{}

		canonRepo, err := canonicalGitHubRepository(entry.Repository)
		if err != nil {
			return doc, fmt.Errorf("plugins[%d]: %w", i, err)
		}
		if regRepo, exists := registryReposByID[id]; exists && regRepo != "" && regRepo != canonRepo {
			return doc, fmt.Errorf("plugins[%d]: repository %q conflicts with registry repository %q for id %q",
				i, canonRepo, regRepo, id)
		}

		if _, ok := allowedAdaptedTiers[entry.Tier]; !ok {
			return doc, fmt.Errorf("plugins[%d]: unsupported tier %q (want native or compatible)", i, entry.Tier)
		}
		if len(entry.Capabilities) == 0 {
			return doc, fmt.Errorf("plugins[%d]: capabilities must be non-empty", i)
		}
		seenCaps := make(map[string]struct{}, len(entry.Capabilities))
		hasNativeCap := false
		for _, capName := range entry.Capabilities {
			if _, ok := allowedAdaptedCapabilities[capName]; !ok {
				return doc, fmt.Errorf("plugins[%d]: unsupported capability %q", i, capName)
			}
			if _, dup := seenCaps[capName]; dup {
				return doc, fmt.Errorf("plugins[%d]: duplicate capability %q", i, capName)
			}
			seenCaps[capName] = struct{}{}
			if _, isNative := nativeTierRequiredCapabilities[capName]; isNative {
				hasNativeCap = true
			}
		}
		if entry.Tier == "native" && !hasNativeCap {
			return doc, fmt.Errorf("plugins[%d]: tier=native requires at least one of manifest-v1, host-bridge-v1, or native-kit", i)
		}
		if err := validateVersionString(entry.VerifiedVersion); err != nil {
			return doc, fmt.Errorf("plugins[%d]: invalid verified_version %q: %w", i, entry.VerifiedVersion, err)
		}
		if err := validateVersionString(entry.MinCPAMPVersion); err != nil {
			return doc, fmt.Errorf("plugins[%d]: invalid min_cpamp_version %q: %w", i, entry.MinCPAMPVersion, err)
		}
		if err := validateVersionString(entry.MinCPAVersion); err != nil {
			return doc, fmt.Errorf("plugins[%d]: invalid min_cpa_version %q: %w", i, entry.MinCPAVersion, err)
		}
		if _, err := time.Parse("2006-01-02", entry.VerifiedAt); err != nil {
			return doc, fmt.Errorf("plugins[%d]: verified_at %q must be YYYY-MM-DD", i, entry.VerifiedAt)
		}
	}
	return doc, nil
}

func TestRepositoryFilesAreValid(t *testing.T) {
	officialBytes, err := os.ReadFile("official.json")
	if err != nil {
		t.Fatalf("read official.json: %v", err)
	}
	officialDoc, err := validateRegistry(officialBytes, true)
	if err != nil {
		t.Fatalf("official.json validation failed: %v", err)
	}

	communityBytes, err := os.ReadFile("community.json")
	if err != nil {
		t.Fatalf("read community.json: %v", err)
	}
	communityDoc, err := validateRegistry(communityBytes, false)
	if err != nil {
		t.Fatalf("community.json validation failed: %v", err)
	}

	registryBytes, err := os.ReadFile("registry.json")
	if err != nil {
		t.Fatalf("read registry.json: %v", err)
	}
	registryDoc, err := validateRegistry(registryBytes, false)
	if err != nil {
		t.Fatalf("registry.json validation failed: %v", err)
	}

	expectedCount := len(officialDoc.Plugins) + len(communityDoc.Plugins)
	if len(registryDoc.Plugins) != expectedCount {
		t.Fatalf("registry.json has %d plugins, want %d (official %d + community %d)",
			len(registryDoc.Plugins), expectedCount, len(officialDoc.Plugins), len(communityDoc.Plugins))
	}

	registryReposByID := make(map[string]string, expectedCount)
	for i, officialPlugin := range officialDoc.Plugins {
		if registryDoc.Plugins[i].ID != officialPlugin.ID {
			t.Fatalf("registry.json[%d] = %q, want official plugin %q (official plugins must always precede community plugins)",
				i, registryDoc.Plugins[i].ID, officialPlugin.ID)
		}
		if officialPlugin.Repository != "" {
			canon, err := canonicalGitHubRepository(officialPlugin.Repository)
			if err != nil {
				t.Fatalf("canonicalize official repo %q: %v", officialPlugin.Repository, err)
			}
			registryReposByID[officialPlugin.ID] = canon
		}
	}

	offset := len(officialDoc.Plugins)
	for j, communityPlugin := range communityDoc.Plugins {
		if _, exists := registryReposByID[communityPlugin.ID]; exists {
			t.Fatalf("plugin ID %q exists in both official.json and community.json", communityPlugin.ID)
		}
		if registryDoc.Plugins[offset+j].ID != communityPlugin.ID {
			t.Fatalf("registry.json[%d] = %q, want community plugin %q",
				offset+j, registryDoc.Plugins[offset+j].ID, communityPlugin.ID)
		}
		if communityPlugin.Repository != "" {
			canon, err := canonicalGitHubRepository(communityPlugin.Repository)
			if err != nil {
				t.Fatalf("canonicalize community repo %q: %v", communityPlugin.Repository, err)
			}
			registryReposByID[communityPlugin.ID] = canon
		}
	}

	adaptedBytes, err := os.ReadFile("adapted.json")
	if err != nil {
		t.Fatalf("read adapted.json: %v", err)
	}
	if _, err := validateAdapted(adaptedBytes, registryReposByID); err != nil {
		t.Fatalf("adapted.json validation failed: %v", err)
	}
}

func TestValidateRegistryEdgeCases(t *testing.T) {
	t.Run("accepts valid official github-release plugin", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 2,
			"plugins": [{
				"id": "cpamp-demo",
				"name": "CPAMP Demo",
				"description": "Demo plugin.",
				"author": "cpamp-hq",
				"version": "1.0.0",
				"repository": "https://github.com/cpamp-hq/cpa-plugin-demo",
				"logo": "https://raw.githubusercontent.com/cpamp-hq/cpa-plugin-demo/main/logo.png",
				"homepage": "https://github.com/cpamp-hq/cpa-plugin-demo",
				"license": "MIT",
				"tags": ["Demo"],
				"locales": {"zh-CN": {"description": "示例插件"}},
				"install": {"type": "github-release"}
			}]
		}`)
		if _, err := validateRegistry(raw, true); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("rejects non-cpamp-hq repository in official.json", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 2,
			"plugins": [{
				"id": "spoof",
				"name": "Spoof",
				"description": "Not official org.",
				"author": "someone",
				"repository": "https://github.com/someone/cpa-plugin-spoof"
			}]
		}`)
		if _, err := validateRegistry(raw, true); err == nil {
			t.Fatalf("expected error for non-cpamp-hq owner in official.json")
		}
	})

	t.Run("rejects path traversal and javascript URLs", func(t *testing.T) {
		cases := [][]byte{
			[]byte(`{"schema_version":2,"plugins":[{"id":"a","name":"A","description":"d","author":"x","repository":"https://github.com/cpamp-hq/../evil/repo"}]}`),
			[]byte(`{"schema_version":2,"plugins":[{"id":"a","name":"A","description":"d","author":"x","repository":"https://github.com/cpamp-hq/repo.git"}]}`),
			[]byte(`{"schema_version":2,"plugins":[{"id":"a","name":"A","description":"d","author":"x","repository":"https://github.com/cpamp-hq/repo","homepage":"javascript:alert(1)"}]}`),
			[]byte(`{"schema_version":2,"plugins":[{"id":"a","name":"A","description":"d","author":"x","version":"v1.0.0","repository":"https://github.com/cpamp-hq/repo"}]}`),
		}
		for i, raw := range cases {
			if _, err := validateRegistry(raw, false); err == nil {
				t.Fatalf("case %d: expected validation error, got nil", i)
			}
		}
	})

	t.Run("rejects direct install in schema_version 1", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 1,
			"plugins": [{
				"id": "direct-one",
				"name": "Direct",
				"description": "Direct install.",
				"author": "author",
				"version": "1.0.0",
				"install": {
					"type": "direct",
					"artifacts": [{
						"goos": "linux",
						"goarch": "amd64",
						"url": "https://example.com/direct.zip",
						"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
					}]
				}
			}]
		}`)
		if _, err := validateRegistry(raw, false); err == nil {
			t.Fatalf("expected error for direct install under schema_version 1")
		}
	})

	t.Run("rejects auth_required true in public store", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 2,
			"plugins": [{
				"id": "demo-auth",
				"name": "Demo Auth",
				"description": "Public plugin mistakenly setting auth_required.",
				"author": "author",
				"version": "1.0.0",
				"repository": "https://github.com/author/demo-auth",
				"install": {"type": "github-release"},
				"auth_required": true
			}]
		}`)
		if _, err := validateRegistry(raw, false); err == nil {
			t.Fatalf("expected error when auth_required is true")
		}
	})
}

func TestValidateAdaptedEdgeCases(t *testing.T) {
	repos := map[string]string{
		"demo": "https://github.com/author/cpa-plugin-demo",
	}

	t.Run("accepts valid native adapted entry", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 1,
			"plugins": [{
				"id": "demo",
				"repository": "https://github.com/author/cpa-plugin-demo",
				"tier": "native",
				"capabilities": ["manifest-v1", "host-bridge-v1", "native-kit"],
				"verified_version": "1.2.0",
				"min_cpamp_version": "2.0.0-rc.1",
				"min_cpa_version": "8.1.29",
				"verified_at": "2026-12-21"
			}]
		}`)
		if _, err := validateAdapted(raw, repos); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("rejects native tier without tier-2 capability", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 1,
			"plugins": [{
				"id": "demo",
				"repository": "https://github.com/author/cpa-plugin-demo",
				"tier": "native",
				"capabilities": ["same-origin-verified"],
				"verified_version": "1.2.0",
				"min_cpamp_version": "2.0.0-rc.1",
				"min_cpa_version": "8.1.29",
				"verified_at": "2026-12-21"
			}]
		}`)
		if _, err := validateAdapted(raw, repos); err == nil {
			t.Fatalf("expected error when tier=native lacks Tier 2 capability")
		}
	})

	t.Run("rejects repository mismatch against registry entry", func(t *testing.T) {
		raw := []byte(`{
			"schema_version": 1,
			"plugins": [{
				"id": "demo",
				"repository": "https://github.com/hijacker/cpa-plugin-demo",
				"tier": "compatible",
				"capabilities": ["same-origin-verified"],
				"verified_version": "1.2.0",
				"min_cpamp_version": "2.0.0-rc.1",
				"min_cpa_version": "8.1.29",
				"verified_at": "2026-12-21"
			}]
		}`)
		if _, err := validateAdapted(raw, repos); err == nil {
			t.Fatalf("expected error on repository mismatch")
		}
	})
}
