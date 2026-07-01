package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/container-factory/tools/pkg/types"
)

func Render(spec *types.Spec, templatePath string) (string, error) {
	tmplContent, err := os.ReadFile(templatePath)
	if err != nil {
		return "", fmt.Errorf("reading template %s: %w", templatePath, err)
	}

	funcMap := template.FuncMap{
		"join":     join,
		"contains": strings.Contains,
	}

	tmpl, err := template.New("dockerfile").Funcs(funcMap).Parse(string(tmplContent))
	if err != nil {
		return "", fmt.Errorf("parsing template: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}

	return buf.String(), nil
}

func RenderToFile(spec *types.Spec, templatePath, outputPath string) error {
	result, err := Render(spec, templatePath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	return nil
}

func join(sep string, items interface{}) string {
	switch v := items.(type) {
	case []string:
		return strings.Join(v, sep)
	case []int:
		strs := make([]string, len(v))
		for i, item := range v {
			strs[i] = strconv.Itoa(item)
		}
		return strings.Join(strs, sep)
	default:
		return ""
	}
}
