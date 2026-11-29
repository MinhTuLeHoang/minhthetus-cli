package git

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/MinhTuLeHoang/minhthetus-cli/internal/config"
)

const (
	// LocalConfigTagConfigKey stores the JSON-encoded RepoTagConfig in .git/config.
	LocalConfigTagConfigKey = "minhthetus.tag.config"

	// VersionPlaceholder is the template token replaced with SemVer in tag patterns.
	VersionPlaceholder = "{{version}}"

	// TSConfigFileName is the temporary TypeScript config file created when user chooses "Not correct".
	TSConfigFileName = "minhthetus-tag-config.ts"
)

var validPatternPartRe = regexp.MustCompile(`^[a-zA-Z0-9._-]*$`)

// RepoTagConfig stores environment tag patterns and optional multi-environment groups.
type RepoTagConfig struct {
	Environments map[string][]string `json:"environments"`
	Groups       map[string][]string `json:"groups,omitempty"`
}

// ValidatePattern validates a single tag template pattern containing {{version}}.
func ValidatePattern(pattern string) error {
	trimmed := strings.TrimSpace(pattern)
	if trimmed == "" {
		return fmt.Errorf("pattern cannot be empty")
	}
	if strings.Count(trimmed, VersionPlaceholder) != 1 {
		return fmt.Errorf("pattern %q must contain %s exactly once", pattern, VersionPlaceholder)
	}
	if strings.ContainsAny(trimmed, " \t\r\n/*") || strings.Contains(trimmed, "..") {
		return fmt.Errorf("pattern %q contains invalid characters (whitespace, '*', '/', or '..')", pattern)
	}
	before, after, _ := strings.Cut(trimmed, VersionPlaceholder)
	if !validPatternPartRe.MatchString(before) || !validPatternPartRe.MatchString(after) {
		return fmt.Errorf("pattern %q may only contain letters, digits, '.', '_', '-' around %s", pattern, VersionPlaceholder)
	}
	return nil
}

// ValidateRepoTagConfig validates environments, patterns, and group references.
func ValidateRepoTagConfig(cfg RepoTagConfig) error {
	if len(cfg.Environments) == 0 {
		return fmt.Errorf("at least one environment must be configured")
	}
	for env, patterns := range cfg.Environments {
		if strings.TrimSpace(env) == "" || strings.ContainsAny(env, " \t\r\n") {
			return fmt.Errorf("invalid environment name %q", env)
		}
		if len(patterns) == 0 {
			return fmt.Errorf("environment %q must have at least one tag pattern", env)
		}
		for _, p := range patterns {
			if err := ValidatePattern(p); err != nil {
				return fmt.Errorf("environment %q: %w", env, err)
			}
		}
	}
	for groupName, members := range cfg.Groups {
		if strings.TrimSpace(groupName) == "" {
			return fmt.Errorf("group name cannot be empty")
		}
		if len(members) == 0 {
			return fmt.Errorf("group %q must reference at least one environment", groupName)
		}
		for _, m := range members {
			if _, ok := cfg.Environments[m]; !ok {
				return fmt.Errorf("group %q references unknown environment %q", groupName, m)
			}
		}
	}
	return nil
}

// FormatTagFromPattern substitutes {{version}} in pattern with ver.String().
func FormatTagFromPattern(pattern string, ver SemVer) string {
	return strings.ReplaceAll(pattern, VersionPlaceholder, ver.String())
}

// MatchTagWithPattern checks whether tag matches pattern and returns its SemVer, 4th numeric revision, and suffix.
func MatchTagWithPattern(tag, pattern string) (SemVer, int, string, bool) {
	before, after, ok := strings.Cut(pattern, VersionPlaceholder)
	if !ok {
		return SemVer{}, 0, "", false
	}

	var reStr string
	var hasSuffixGroup bool
	switch {
	case before != "" && after != "":
		reStr = regexp.QuoteMeta(before) + `(\d+\.\d+\.\d+)(?:\.(\d+))?` + regexp.QuoteMeta(after)
	case before != "" && after == "":
		reStr = `^` + regexp.QuoteMeta(before) + `(\d+\.\d+\.\d+)(?:\.(\d+))?(?:[-+]([a-zA-Z0-9._-]+))?$`
		hasSuffixGroup = true
	case before == "" && after != "":
		reStr = `^(\d+\.\d+\.\d+)(?:\.(\d+))?` + regexp.QuoteMeta(after) + `(?:[-+._]([a-zA-Z0-9._-]+))?$`
		hasSuffixGroup = true
	default:
		reStr = `^(\d+\.\d+\.\d+)(?:\.(\d+))?(?:[-+]([a-zA-Z0-9._-]+))?$`
		hasSuffixGroup = true
	}

	re := regexp.MustCompile(reStr)
	m := re.FindStringSubmatch(strings.TrimSpace(tag))
	if m == nil {
		return SemVer{}, 0, "", false
	}

	suffix := ""
	if hasSuffixGroup && len(m) > 3 {
		suffix = m[3]
	}
	ver, rev, suf, err := parseTagVersionParts(m[1], m[2], suffix)
	if err != nil {
		return SemVer{}, 0, "", false
	}
	return ver, rev, suf, true
}

// FindLatestTagForPattern finds the highest-version tag matching pattern.
func FindLatestTagForPattern(tags []string, pattern string) (string, SemVer, bool) {
	var bestTag string
	var bestVer SemVer
	bestRev := 0
	bestSuffix := ""
	found := false

	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		ver, rev, suffix, ok := MatchTagWithPattern(tag, pattern)
		if !ok {
			continue
		}
		if !found || compareTagVersion(ver, rev, suffix, bestVer, bestRev, bestSuffix) > 0 {
			bestTag = tag
			bestVer = ver
			bestRev = rev
			bestSuffix = suffix
			found = true
		}
	}

	return bestTag, bestVer, found
}

// ComputeBaseVersionForPatterns computes per-pattern latest tags and the overall highest base SemVer.
func ComputeBaseVersionForPatterns(tags []string, patterns []string) ([]PrefixLatest, SemVer) {
	details := make([]PrefixLatest, 0, len(patterns))
	base := SemVer{}
	hasAny := false

	for _, pattern := range patterns {
		latestTag, ver, found := FindLatestTagForPattern(tags, pattern)
		details = append(details, PrefixLatest{
			Prefix:    pattern,
			LatestTag: latestTag,
			Version:   ver,
			Found:     found,
		})
		if found && (!hasAny || ver.Compare(base) > 0) {
			base = ver
			hasAny = true
		}
	}

	return details, base
}

var knownEnvSuffixes = []string{
	"loadtest", "staging", "sandbox", "release", "prod", "stg", "uat", "dev", "qc",
}

func extractEnvSuffixToken(suffix string) string {
	lower := strings.ToLower(suffix)
	for _, kw := range knownEnvSuffixes {
		if lower == kw || strings.HasPrefix(lower, kw+"-") || strings.HasPrefix(lower, kw+"_") {
			return suffix[:len(kw)]
		}
	}
	return ""
}

func classifyPatternEnv(pattern string) string {
	lower := strings.ToLower(pattern)
	switch {
	case pattern == "v"+VersionPlaceholder || pattern == VersionPlaceholder ||
		strings.Contains(lower, "prod") || strings.Contains(lower, "release"):
		return "prod"
	case strings.Contains(lower, "loadtest") || strings.Contains(lower, "load") || strings.Contains(lower, "perf"):
		return "loadtest"
	case strings.Contains(lower, "staging") || strings.Contains(lower, "stg"):
		return "staging"
	case strings.Contains(lower, "sandbox"):
		return "sandbox"
	case strings.Contains(lower, "uat"):
		return "uat"
	case strings.Contains(lower, "dev"):
		return "dev"
	case strings.Contains(lower, "qc"):
		return "qc"
	default:
		cleaned := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(pattern, VersionPlaceholder), "-"), "_")
		cleaned = strings.TrimSuffix(cleaned, "-v")
		cleaned = strings.TrimSuffix(cleaned, "_v")
		if cleaned == "" {
			return "sandbox"
		}
		return strings.ToLower(cleaned)
	}
}

// DetectTagEnvironments inspects existing repository tags and infers environments and their patterns.
// Falls back to default sandbox/prod patterns when no matching tags exist.
func DetectTagEnvironments(tags []string) RepoTagConfig {
	envs := make(map[string][]string)
	seen := make(map[string]map[string]bool)

	addPattern := func(env, pattern string) {
		if seen[env] == nil {
			seen[env] = make(map[string]bool)
		}
		if seen[env][pattern] {
			return
		}
		seen[env][pattern] = true
		envs[env] = append(envs[env], pattern)
	}

	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		m := tagDiscoveryRe.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		prefix := m[1]
		pattern := prefix + VersionPlaceholder
		if m[4] != "" {
			if envTok := extractEnvSuffixToken(m[4]); envTok != "" {
				pattern = prefix + VersionPlaceholder + "-" + envTok
			}
		}
		envName := classifyPatternEnv(pattern)
		addPattern(envName, pattern)
	}

	if len(envs) == 0 {
		return RepoTagConfig{
			Environments: map[string][]string{
				"sandbox": {"qc-v" + VersionPlaceholder, "stg-v" + VersionPlaceholder},
				"prod":    {"v" + VersionPlaceholder},
			},
		}
	}

	for env := range envs {
		sort.Strings(envs[env])
	}

	return RepoTagConfig{Environments: envs}
}

// SortedEnvNames returns environment names sorted alphabetically with "prod" placed last.
func SortedEnvNames(cfg RepoTagConfig) []string {
	names := make([]string, 0, len(cfg.Environments))
	hasProd := false
	for name := range cfg.Environments {
		if name == "prod" {
			hasProd = true
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if hasProd {
		names = append(names, "prod")
	}
	return names
}

// NonProdEnvNames returns sorted environment names excluding "prod".
func NonProdEnvNames(cfg RepoTagConfig) []string {
	names := make([]string, 0, len(cfg.Environments))
	for name := range cfg.Environments {
		if name == "prod" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SortedGroupNames returns configured group names sorted alphabetically.
func SortedGroupNames(cfg RepoTagConfig) []string {
	names := make([]string, 0, len(cfg.Groups))
	for name := range cfg.Groups {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// PatternsForGroup collects deduplicated patterns across all member environments in a group.
func PatternsForGroup(cfg RepoTagConfig, groupName string) []string {
	members := cfg.Groups[groupName]
	seen := make(map[string]bool)
	var patterns []string
	for _, env := range members {
		for _, p := range cfg.Environments[env] {
			if !seen[p] {
				seen[p] = true
				patterns = append(patterns, p)
			}
		}
	}
	return patterns
}

// TargetOption represents a selectable environment or group in the UI.
type TargetOption struct {
	Label    string
	Display  string
	Patterns []string
}

// BuildTargetOptions orders selectable targets as:
// 1. Standalone environments not belonging to any group ("prod" first, then others alphabetically)
// 2. Configured groups (alphabetically)
// 3. Individual environments that belong to a group (placed at the end, alphabetically)
func BuildTargetOptions(cfg RepoTagConfig) []TargetOption {
	inGroup := make(map[string]bool)
	for _, members := range cfg.Groups {
		for _, m := range members {
			inGroup[m] = true
		}
	}

	var ungrouped []string
	var groupedEnvs []string
	for env := range cfg.Environments {
		if inGroup[env] {
			groupedEnvs = append(groupedEnvs, env)
		} else {
			ungrouped = append(ungrouped, env)
		}
	}
	sort.Slice(ungrouped, func(i, j int) bool {
		if ungrouped[i] == "prod" {
			return true
		}
		if ungrouped[j] == "prod" {
			return false
		}
		return ungrouped[i] < ungrouped[j]
	})
	sort.Strings(groupedEnvs)

	opts := make([]TargetOption, 0, len(cfg.Environments)+len(cfg.Groups))
	for _, env := range ungrouped {
		patterns := cfg.Environments[env]
		opts = append(opts, TargetOption{
			Label:    fmt.Sprintf("%s (%s)", env, strings.Join(patterns, ", ")),
			Display:  env,
			Patterns: patterns,
		})
	}
	for _, g := range SortedGroupNames(cfg) {
		patterns := PatternsForGroup(cfg, g)
		if len(patterns) == 0 {
			continue
		}
		opts = append(opts, TargetOption{
			Label:    fmt.Sprintf("[Group] %s (%s)", g, strings.Join(patterns, ", ")),
			Display:  g,
			Patterns: patterns,
		})
	}
	for _, env := range groupedEnvs {
		patterns := cfg.Environments[env]
		opts = append(opts, TargetOption{
			Label:    fmt.Sprintf("%s (%s)", env, strings.Join(patterns, ", ")),
			Display:  env,
			Patterns: patterns,
		})
	}
	return opts
}

// MarshalRepoTagConfig serializes RepoTagConfig as compact JSON for .git/config storage.
func MarshalRepoTagConfig(cfg RepoTagConfig) (string, error) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// LoadOrMigrateRepoTagConfig loads RepoTagConfig from minhthetus.tag.config, or migrates legacy sandbox/prod rules.
func LoadOrMigrateRepoTagConfig(rawConfigJSON, rawSandbox, rawProd string) (RepoTagConfig, bool, error) {
	if strings.TrimSpace(rawConfigJSON) != "" {
		var cfg RepoTagConfig
		if err := json.Unmarshal([]byte(rawConfigJSON), &cfg); err != nil {
			return RepoTagConfig{}, false, fmt.Errorf("invalid %s JSON: %w", LocalConfigTagConfigKey, err)
		}
		if err := ValidateRepoTagConfig(cfg); err != nil {
			return RepoTagConfig{}, false, err
		}
		return cfg, true, nil
	}

	sandboxPrefixes := ParsePrefixRule(rawSandbox)
	prodPrefixes := ParsePrefixRule(rawProd)
	if len(sandboxPrefixes) == 0 && len(prodPrefixes) == 0 {
		return RepoTagConfig{}, false, nil
	}

	toPatterns := func(prefixes []string) []string {
		out := make([]string, 0, len(prefixes))
		for _, p := range prefixes {
			if p == config.NoPrefixToken {
				out = append(out, VersionPlaceholder)
			} else {
				out = append(out, p+VersionPlaceholder)
			}
		}
		return out
	}

	cfg := RepoTagConfig{Environments: make(map[string][]string)}
	if len(sandboxPrefixes) > 0 {
		cfg.Environments["sandbox"] = toPatterns(sandboxPrefixes)
	}
	if len(prodPrefixes) > 0 {
		cfg.Environments["prod"] = toPatterns(prodPrefixes)
	}
	if err := ValidateRepoTagConfig(cfg); err != nil {
		return RepoTagConfig{}, false, err
	}
	return cfg, true, nil
}

// RenderTSConfig formats a RepoTagConfig as an editable TypeScript file with guidance comments.
func RenderTSConfig(cfg RepoTagConfig) string {
	var b strings.Builder
	b.WriteString("// Tag configuration for this repository (minhthetus-cli).\n")
	b.WriteString("// Edit the object below, save this file, and select \"Updated\" in the terminal.\n")
	b.WriteString("//\n")
	b.WriteString("// - environments: map each environment name to one or more tag patterns.\n")
	b.WriteString("// - Use \"{{version}}\" as the version placeholder:\n")
	b.WriteString("//     * \"v{{version}}\"      -> v1.2.3 (also matches v1.2.3-rebuild, v8.5.4.1)\n")
	b.WriteString("//     * \"stg-v{{version}}\"  -> stg-v1.2.3\n")
	b.WriteString("//     * \"v{{version}}-qc\"   -> v1.2.3-qc (also matches abcv1.2.3-qc-rebuild12)\n")
	b.WriteString("//     * \"{{version}}\"       -> 1.2.3 (bare version without prefix)\n")
	b.WriteString("// - groups (optional): combine multiple non-prod environments to tag together in one step.\n")
	b.WriteString("//     e.g. groups: { \"sandbox + staging\": [\"sandbox\", \"staging\"] }\n\n")
	b.WriteString("export const config = {\n")
	b.WriteString("  environments: {\n")
	for _, env := range SortedEnvNames(cfg) {
		patterns := cfg.Environments[env]
		quoted := make([]string, 0, len(patterns))
		for _, p := range patterns {
			quoted = append(quoted, fmt.Sprintf("%q", p))
		}
		b.WriteString(fmt.Sprintf("    %q: [%s],\n", env, strings.Join(quoted, ", ")))
	}
	b.WriteString("  },\n")
	if len(cfg.Groups) > 0 {
		b.WriteString("  groups: {\n")
		for _, g := range SortedGroupNames(cfg) {
			members := cfg.Groups[g]
			quoted := make([]string, 0, len(members))
			for _, m := range members {
				quoted = append(quoted, fmt.Sprintf("%q", m))
			}
			b.WriteString(fmt.Sprintf("    %q: [%s],\n", g, strings.Join(quoted, ", ")))
		}
		b.WriteString("  },\n")
	} else {
		b.WriteString("  // groups: {\n")
		b.WriteString("  //   \"sandbox + staging\": [\"sandbox\", \"staging\"],\n")
		b.WriteString("  // },\n")
	}
	b.WriteString("};\n")
	return b.String()
}

// ParseTSConfig parses a user-edited TypeScript config file into a validated RepoTagConfig.
func ParseTSConfig(src string) (RepoTagConfig, error) {
	cleaned := stripJSComments(src)
	cleaned = strings.TrimSpace(cleaned)

	// Extract the object literal `{ ... }` from `export const config = { ... };`
	start := strings.IndexByte(cleaned, '{')
	end := strings.LastIndexByte(cleaned, '}')
	if start == -1 || end == -1 || end <= start {
		return RepoTagConfig{}, fmt.Errorf("could not find config object `{ ... }` in .ts file")
	}
	objLiteral := cleaned[start : end+1]

	jsonStr := normalizeJSObjectToJSON(objLiteral)
	var cfg RepoTagConfig
	if err := json.Unmarshal([]byte(jsonStr), &cfg); err != nil {
		return RepoTagConfig{}, fmt.Errorf("invalid config syntax: %w", err)
	}
	if err := ValidateRepoTagConfig(cfg); err != nil {
		return RepoTagConfig{}, err
	}
	return cfg, nil
}

func stripJSComments(src string) string {
	var out strings.Builder
	out.Grow(len(src))
	inString := byte(0)
	escaped := false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString != 0 {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == inString {
				inString = 0
			}
			continue
		}

		if c == '"' || c == '\'' || c == '`' {
			inString = c
			out.WriteByte(c)
			continue
		}

		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				for i < len(src) && src[i] != '\n' {
					i++
				}
				if i < len(src) {
					out.WriteByte('\n')
				}
				continue
			}
			if src[i+1] == '*' {
				i += 2
				for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
					i++
				}
				i++
				continue
			}
		}

		out.WriteByte(c)
	}
	return out.String()
}

var unquotedKeyRe = regexp.MustCompile(`([\{\[,]\s*)([a-zA-Z_][a-zA-Z0-9_-]*)\s*:`)
var trailingCommaRe = regexp.MustCompile(`,(\s*[\}\]])`)

func normalizeJSObjectToJSON(src string) string {
	// Convert single-quoted strings to double-quoted strings safely
	var b strings.Builder
	b.Grow(len(src))
	inDouble := false
	inSingle := false
	escaped := false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inDouble {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if escaped {
				b.WriteByte(c)
				escaped = false
			} else if c == '\\' {
				b.WriteByte(c)
				escaped = true
			} else if c == '\'' {
				b.WriteByte('"')
				inSingle = false
			} else if c == '"' {
				b.WriteString(`\"`)
			} else {
				b.WriteByte(c)
			}
			continue
		}
		if c == '"' {
			inDouble = true
			b.WriteByte(c)
		} else if c == '\'' {
			inSingle = true
			b.WriteByte('"')
		} else {
			b.WriteByte(c)
		}
	}

	s := b.String()
	s = unquotedKeyRe.ReplaceAllString(s, `$1"$2":`)
	s = trailingCommaRe.ReplaceAllString(s, `$1`)
	return s
}
