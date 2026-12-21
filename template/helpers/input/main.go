package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"

	"go.jlucktay.dev/adventofcode/aocautoself/pkg/fetch"
	"go.jlucktay.dev/adventofcode/template/helpers"
)

func main() {
	gitTop, err := helpers.Setup()
	if err != nil {
		slog.Error("setting up",
			slog.Any("err", err))

		os.Exit(1)
	}

	td, _, targetDirectory, err := helpers.Target(gitTop)
	if err != nil {
		slog.Error("lining up targets",
			slog.Any("err", err))

		os.Exit(1)
	}

	inputTxtFilePath := filepath.Join(targetDirectory, "cmd", "input.txt")

	if _, err := os.Stat(inputTxtFilePath); err == nil {
		slog.Warn("input file already exists, exiting", slog.String("target", inputTxtFilePath))

		return
	}

	ffxCookie, err := fetch.FirefoxCookie()
	if err != nil {
		slog.Error("getting cookie from Firefox",
			slog.Any("err", err))

		os.Exit(1)
	}

	slog.Info("fetching input for day",
		slog.Int("day", td.Day), slog.Int("year", td.Year))

	inputTxt, err := fetch.Input(context.TODO(), ffxCookie, td.Year, td.Day)
	if err != nil {
		slog.Error("getting input text from AOC",
			slog.Any("err", err))

		os.Exit(1)
	}

	slog.Info("writing today's input to file",
		slog.String("path", inputTxtFilePath),
		slog.Int("day", td.Day), slog.Int("year", td.Year))

	if err := os.WriteFile(inputTxtFilePath, []byte(inputTxt), 0o640); err != nil {
		slog.Error("writing input text to file",
			slog.Any("err", err))

		os.Exit(1)
	}

	slog.Info("input written to file OK",
		slog.String("path", inputTxtFilePath),
		slog.Int("day", td.Day), slog.Int("year", td.Year))
}
