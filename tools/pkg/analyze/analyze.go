package analyze

import (
	"os"
	"path/filepath"
	"strings"
)

func DetectLanguage(sourceDir string) (string, int) {
	files := make(map[string]bool)
	extensions := make(map[string]bool)

	filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
			return filepath.SkipDir
		}
		if !info.IsDir() {
			base := info.Name()
			files[base] = true
			if idx := strings.LastIndex(base, "."); idx >= 0 {
				extensions[base[idx:]] = true
			}
		}
		return nil
	})

	score := make(map[string]int)

	if files["Cargo.toml"] {
		score["rust"] = 10
	}
	if files["go.mod"] || files["go.sum"] {
		score["go"] = 10
	}
	if files["package.json"] {
		score["node"] = 10
	}
	if files["pyproject.toml"] || files["setup.py"] || files["requirements.txt"] {
		score["python"] = 10
	}
	if files["Makefile"] || files["CMakeLists.txt"] {
		score["c"] += 3
	}
	if files["pom.xml"] || files["build.gradle"] {
		score["java"] = 10
	}
	if files["Gemfile"] {
		score["ruby"] = 10
	}

	extScores := map[string]string{
		".rs":   "rust",
		".go":   "go",
		".ts":   "node",
		".js":   "node",
		".py":   "python",
		".c":    "c",
		".cpp":  "c",
		".java": "java",
		".rb":   "ruby",
	}

	for ext, lang := range extScores {
		if extensions[ext] {
			if _, ok := score[lang]; !ok {
				score[lang] = 0
			}
			score[lang] += 2
		}
	}

	if len(score) == 0 {
		return "unknown", 0
	}

	bestLang := ""
	bestScore := 0
	for lang, s := range score {
		if s > bestScore {
			bestScore = s
			bestLang = lang
		}
	}
	return bestLang, bestScore
}
