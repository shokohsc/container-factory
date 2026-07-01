package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/container-factory/tools/pkg/analyze"
	"github.com/container-factory/tools/pkg/generate"
	"github.com/container-factory/tools/pkg/llm"
	"github.com/container-factory/tools/pkg/registry"
	"github.com/container-factory/tools/pkg/render"
	"github.com/container-factory/tools/pkg/review"
	"github.com/container-factory/tools/pkg/types"
	"github.com/container-factory/tools/pkg/validate"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var promptsDir = "prompts"

var validNameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var (
	imagesDir    = "images"
	templatesDir = "templates"
	registryFile = "registry/index.yaml"
)

func validateName(name string) error {
	if !validNameRE.MatchString(name) {
		return fmt.Errorf("invalid name '%s': use only [a-zA-Z0-9_-]", name)
	}
	return nil
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "cfctl",
		Short: "Container Factory - Docker image generation and publishing pipeline",
	}

	// analyze subcommand
	var analyzeSource string
	var analyzeName string
	var analyzeCmd = &cobra.Command{
		Use:   "analyze",
		Short: "Detect language/runtime from upstream source",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(analyzeName); err != nil {
				return err
			}
			lang, score := analyze.DetectLanguage(analyzeSource)
			fmt.Printf("Detected language: %s (score: %d)\n", lang, score)
			return nil
		},
	}
	analyzeCmd.Flags().StringVar(&analyzeSource, "source", "", "Path to upstream source directory")
	analyzeCmd.Flags().StringVar(&analyzeName, "name", "", "Image name")
	analyzeCmd.MarkFlagRequired("source")
	analyzeCmd.MarkFlagRequired("name")

	// generate subcommand
	var generateName string
	var generateSource string
	var generateLanguage string
	var generateSourceDir string
	var generateLLM bool
	var generateLLMModel string
	var generateLLMProvider string
	var generateCmd = &cobra.Command{
		Use:   "generate",
		Short: "Produce structured metadata spec",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(generateName); err != nil {
				return err
			}

			if generateLLM {
				llmCfg := llm.ResolveConfig(generateLLM, generateLLMProvider, generateLLMModel)
				if llmCfg.APIKey == "" {
					return fmt.Errorf("LLM API key not set. Provide via --llm-provider or CFCTL_LLM_API_KEY (default) / CFCTL_LLM_HOMELAB_API_KEY env vars")
				}
				if generateSourceDir == "" {
					return fmt.Errorf("--source-dir is required when using --llm")
				}
				client := llm.New(llmCfg.BaseURL, llmCfg.APIKey, llmCfg.Model)
				fmt.Printf("Using LLM: %s via %s\n", llmCfg.Model, llmCfg.BaseURL)

				spec, err := generate.GenerateWithLLM(generateName, generateSource, generateSourceDir, client, promptsDir)
				if err != nil {
					return fmt.Errorf("LLM spec generation: %w", err)
				}
				specPath := filepath.Join(imagesDir, generateName, "metadata.yaml")
				if err := generate.WriteSpec(spec, specPath); err != nil {
					return fmt.Errorf("writing spec: %w", err)
				}
				fmt.Printf("Generated spec for %s at %s\n", generateName, specPath)
				return nil
			}

			if generateLanguage == "" || generateLanguage == "auto" {
				if generateSourceDir != "" {
					lang, score := analyze.DetectLanguage(generateSourceDir)
					if lang != "" && lang != "unknown" {
						fmt.Printf("Auto-detected language: %s (score: %d)\n", lang, score)
						generateLanguage = lang
					}
				}
				if generateLanguage == "" || generateLanguage == "auto" {
					generateLanguage = "go"
					fmt.Printf("Language not specified, defaulting to: %s\n", generateLanguage)
				}
			}
			spec, err := generate.Generate(generateName, generateSource, generateLanguage)
			if err != nil {
				return fmt.Errorf("generating spec: %w", err)
			}
			specPath := filepath.Join(imagesDir, generateName, "metadata.yaml")
			if err := generate.WriteSpec(spec, specPath); err != nil {
				return fmt.Errorf("writing spec: %w", err)
			}
			fmt.Printf("Generated spec for %s at %s\n", generateName, specPath)
			return nil
		},
	}
	generateCmd.Flags().StringVar(&generateName, "name", "", "Image name")
	generateCmd.Flags().StringVar(&generateSource, "source", "", "Upstream source URL")
	generateCmd.Flags().StringVar(&generateLanguage, "language", "", "Programming language (go, rust, node, python)")
	generateCmd.Flags().StringVar(&generateSourceDir, "source-dir", "", "Local source directory for auto-detection or LLM analysis")
	generateCmd.Flags().BoolVar(&generateLLM, "llm", false, "Use LLM to generate spec from source analysis")
	generateCmd.Flags().StringVar(&generateLLMModel, "llm-model", "", "LLM model (overrides env)")
	generateCmd.Flags().StringVar(&generateLLMProvider, "llm-provider", "", "LLM provider: default or homelab (overrides CFCTL_LLM_PROVIDER)")
	generateCmd.MarkFlagRequired("name")
	generateCmd.MarkFlagRequired("source")

	// validate subcommand
	var validateCmd = &cobra.Command{
		Use:   "validate [metadata.yaml path]",
		Short: "Enforce security/standards policies on the spec",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			spec, err := readSpec(path)
			if err != nil {
				return err
			}
			errs := validate.Validate(spec)
			if len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(os.Stderr, "ERROR: %v\n", e)
				}
				return fmt.Errorf("validation failed with %d error(s)", len(errs))
			}
			fmt.Printf("Validation passed: %s\n", path)
			return nil
		},
	}

	// render subcommand
	var renderName string
	var renderCmd = &cobra.Command{
		Use:   "render",
		Short: "Render Dockerfile from spec + template",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(renderName); err != nil {
				return err
			}
			specPath := filepath.Join(imagesDir, renderName, "metadata.yaml")
			spec, err := readSpec(specPath)
			if err != nil {
				return err
			}

			templatePath := filepath.Join(templatesDir, spec.BaseTemplate, "Dockerfile.j2")
			if _, err := os.Stat(templatePath); os.IsNotExist(err) {
				return fmt.Errorf("template not found: %s", templatePath)
			}

			outputPath := filepath.Join(imagesDir, renderName, "Dockerfile")
			if err := render.RenderToFile(spec, templatePath, outputPath); err != nil {
				return fmt.Errorf("rendering Dockerfile: %w", err)
			}
			fmt.Printf("Rendered Dockerfile at %s\n", outputPath)
			return nil
		},
	}
	renderCmd.Flags().StringVar(&renderName, "name", "", "Image name")
	renderCmd.MarkFlagRequired("name")

	// review subcommand
	var reviewName string
	var reviewFail bool
	var reviewLLM bool
	var reviewLLMModel string
	var reviewLLMProvider string
	var reviewCmd = &cobra.Command{
		Use:   "review",
		Short: "Check Dockerfile for labels, HEALTHCHECK, security",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(reviewName); err != nil {
				return err
			}
			imageDir := filepath.Join(imagesDir, reviewName)
			specPath := filepath.Join(imageDir, "metadata.yaml")
			dockerfilePath := filepath.Join(imageDir, "Dockerfile")

			spec, err := readSpec(specPath)
			if err != nil {
				return err
			}

			dockerfileContent, err := os.ReadFile(dockerfilePath)
			if err != nil {
				return fmt.Errorf("reading Dockerfile: %w", err)
			}

			var allIssues []string
			allIssues = append(allIssues, review.CheckSecurity(spec)...)
			allIssues = append(allIssues, review.CheckLabels(string(dockerfileContent))...)
			allIssues = append(allIssues, review.CheckHealthcheck(string(dockerfileContent))...)

			if len(allIssues) > 0 {
				fmt.Println("Policy review issues found:")
				for _, issue := range allIssues {
					fmt.Printf("  - %s\n", issue)
				}
				if reviewFail {
					return fmt.Errorf("review failed with %d issue(s)", len(allIssues))
				}
			} else {
				fmt.Printf("Policy review passed for %s\n", reviewName)
			}

			if reviewLLM {
				llmCfg := llm.ResolveConfig(reviewLLM, reviewLLMProvider, reviewLLMModel)
				if llmCfg.APIKey == "" {
					return fmt.Errorf("LLM API key not set for review")
				}
				client := llm.New(llmCfg.BaseURL, llmCfg.APIKey, llmCfg.Model)
				fmt.Printf("\nLLM review using %s via %s:\n", llmCfg.Model, llmCfg.BaseURL)

				llmReview, err := review.ReviewWithLLM(spec, string(dockerfileContent), client, promptsDir)
				if err != nil {
					return fmt.Errorf("LLM review: %w", err)
				}
				fmt.Println(llmReview)
			}
			return nil
		},
	}
	reviewCmd.Flags().StringVar(&reviewName, "name", "", "Image name")
	reviewCmd.Flags().BoolVar(&reviewFail, "fail", false, "Exit non-zero on issues")
	reviewCmd.Flags().BoolVar(&reviewLLM, "llm", false, "Use LLM for additional review")
	reviewCmd.Flags().StringVar(&reviewLLMModel, "llm-model", "", "LLM model (overrides env)")
	reviewCmd.Flags().StringVar(&reviewLLMProvider, "llm-provider", "", "LLM provider: default or homelab (overrides CFCTL_LLM_PROVIDER)")
	reviewCmd.MarkFlagRequired("name")

	// update-index subcommand
	var updateIndexName string
	var updateIndexVersion string
	var updateIndexCmd = &cobra.Command{
		Use:   "update-index",
		Short: "Update registry index after publish",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(updateIndexName); err != nil {
				return err
			}
			idx, err := registry.Update(updateIndexName, updateIndexVersion, registryFile)
			if err != nil {
				return fmt.Errorf("updating registry index: %w", err)
			}
			fmt.Printf("Updated registry index for %s @ %s (total: %d images)\n",
				updateIndexName, updateIndexVersion, len(idx.Images))
			return nil
		},
	}
	updateIndexCmd.Flags().StringVar(&updateIndexName, "name", "", "Image name")
	updateIndexCmd.Flags().StringVar(&updateIndexVersion, "version", "", "Image version")
	updateIndexCmd.MarkFlagRequired("name")
	updateIndexCmd.MarkFlagRequired("version")

	rootCmd.AddCommand(analyzeCmd, generateCmd, validateCmd, renderCmd, reviewCmd, updateIndexCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func readSpec(path string) (*types.Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading spec: %w", err)
	}

	var spec types.Spec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}

	return &spec, nil
}
