package validate

import (
	"fmt"
	"regexp"

	"github.com/container-factory/tools/pkg/types"
)

var validNameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var validTemplates = map[string]bool{
	"alpine":     true,
	"debian":     true,
	"distroless": true,
	"scratch":    true,
}

const securityUIDMin = 1000

func Validate(spec *types.Spec) []error {
	var errs []error

	checkField := func(name string, present bool) {
		if !present {
			errs = append(errs, fmt.Errorf("missing required field: %s", name))
		}
	}

	checkField("name", spec.Name != "")
	checkField("source", spec.Source != "")
	checkField("language", spec.Language != "")
	checkField("base_template", spec.BaseTemplate != "")

	if spec.Name != "" && !validNameRE.MatchString(spec.Name) {
		errs = append(errs, fmt.Errorf("invalid name '%s': use only [a-zA-Z0-9_-]", spec.Name))
	}

	if spec.BaseTemplate != "" && !validTemplates[spec.BaseTemplate] {
		errs = append(errs, fmt.Errorf("invalid base_template '%s': must be one of alpine, debian, distroless, scratch", spec.BaseTemplate))
	}

	if spec.UID == 0 {
		errs = append(errs, fmt.Errorf("uid must be non-root (uid=0 is not allowed)"))
	} else if spec.UID < securityUIDMin {
		errs = append(errs, fmt.Errorf("uid %d is below minimum recommended UID %d", spec.UID, securityUIDMin))
	}

	if spec.GID == 0 {
		errs = append(errs, fmt.Errorf("gid must be non-root (gid=0 is not allowed)"))
	}

	if spec.BaseTemplate == "distroless" || spec.BaseTemplate == "scratch" {
		if len(spec.RuntimePackages) > 0 {
			errs = append(errs, fmt.Errorf("runtime packages not allowed with base template '%s'", spec.BaseTemplate))
		}
	}

	return errs
}
