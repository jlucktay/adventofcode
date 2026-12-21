package main

import (
	"html/template"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"go.jlucktay.dev/adventofcode/template/helpers"
)

func main() {
	gitTop, err := helpers.Setup()
	if err != nil {
		slog.Error("setting up",
			slog.Any("err", err))

		os.Exit(1)
	}

	tmplDir := filepath.Join(gitTop, "template")

	tmplFiles := filepath.Join(tmplDir, "*.tmpl")

	tmpl, err := template.ParseGlob(tmplFiles)
	if err != nil {
		slog.Error("parsing template files",
			slog.Any("err", err),
			slog.String("files", tmplFiles))

		os.Exit(1)
	}

	td, dayLZ, targetDirectory, err := helpers.Target(gitTop)
	if err != nil {
		slog.Error("lining up targets",
			slog.Any("err", err))

		os.Exit(1)
	}

	for _, t := range tmpl.Templates() {
		targetFilename := strings.TrimSuffix(t.Name(), ".tmpl")
		targetFilename = strings.ReplaceAll(targetFilename, "00", dayLZ)

		templateTargetDir := targetDirectory

		if strings.HasSuffix(targetFilename, "main.go") || strings.HasSuffix(targetFilename, "embed.go") {
			templateTargetDir = filepath.Join(templateTargetDir, "cmd")
		}

		targetDirFile := filepath.Join(templateTargetDir, targetFilename)

		if _, err := os.Stat(targetDirFile); err == nil {
			slog.Warn("target already exists, continuing with next template", slog.String("target", targetDirFile))
			continue
		}

		if err := os.MkdirAll(templateTargetDir, 0o750); err != nil {
			slog.Error("making target directories",
				slog.Any("err", err),
				slog.String("target", templateTargetDir))

			os.Exit(1)
		}

		slog.Info("target", slog.String("file", targetDirFile))

		f, err := os.Create(targetDirFile)
		if err != nil {
			slog.Error("creating target file",
				slog.Any("err", err),
				slog.String("file", targetDirFile))

			os.Exit(1)
		}
		defer f.Close()

		if err := tmpl.ExecuteTemplate(f, t.Name(), td); err != nil {
			slog.Error("executing template files",
				slog.Any("err", err),
				slog.String("files", tmplFiles))

			os.Exit(1)
		}
	}
}
