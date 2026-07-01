package review

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/container-factory/tools/pkg/types"
)

var packageManagers = map[string]bool{
	"apt": true, "apt-get": true, "apk": true,
	"yum": true, "dnf": true, "pip": true, "npm": true, "gem": true,
}

var labelContinuationRE = regexp.MustCompile(`\\\s*\n`)

var requiredLabels = []string{
	"org.opencontainers.image.title",
	"org.opencontainers.image.description",
	"org.opencontainers.image.version",
	"org.opencontainers.image.source",
	"org.opencontainers.image.licenses",
}

func CheckSecurity(spec *types.Spec) []string {
	var issues []string

	if spec.UID == 0 {
		issues = append(issues, "Image runs as root (uid=0)")
	}

	var found []string
	for _, pkg := range spec.RuntimePackages {
		if packageManagers[pkg] {
			found = append(found, pkg)
		}
	}
	if len(found) > 0 {
		issues = append(issues, fmt.Sprintf("Package manager(s) found in runtime image: %s", strings.Join(found, ", ")))
	}

	return issues
}

func CheckLabels(content string) []string {
	var issues []string

	flat := labelContinuationRE.ReplaceAllString(content, "")

	for _, label := range requiredLabels {
		pattern := fmt.Sprintf(`LABEL\s+.*%s\s*=`, regexp.QuoteMeta(label))
		matched, _ := regexp.MatchString(pattern, flat)
		if !matched {
			issues = append(issues, fmt.Sprintf("Missing required label: %s", label))
		}
	}
	return issues
}

func CheckHealthcheck(content string) []string {
	matched, _ := regexp.MatchString(`(?m)^\s*HEALTHCHECK\s`, content)
	if !matched {
		return []string{"Missing HEALTHCHECK instruction"}
	}
	return nil
}
