// Package helpers with (1) templating code to match today's date, and (2) downloading 'input.txt' files using the appropriate cookie from Firefox.
// These only really work from inside my 'adventofcode' repo, and should be executed directly with 'go run'.
package helpers

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lmittmann/tint"
)

type TmplData struct {
	Day, Year int
}

func Setup() (string, error) {
	slog.SetDefault(
		slog.New(
			tint.NewTextHandler(os.Stderr, &tint.Options{TimeFormat: time.RFC3339}),
		),
	)

	gitTopCmd := exec.Command("git", "rev-parse", "--show-toplevel")

	gitTopOutput, err := gitTopCmd.CombinedOutput()
	if err != nil {
		slog.Error("running git command to find repo's top level",
			slog.String("command", gitTopCmd.String()),
			slog.Any("err", err),
			slog.String("output", string(gitTopOutput)))

		return "", fmt.Errorf("running git command to find repo's top level: %w", err)
	}

	gitTop := strings.TrimSpace(string(gitTopOutput))

	return gitTop, nil
}

func Target(gitTop string) (TmplData, string, string, error) {
	now := time.Now()
	td := TmplData{
		Day:  now.Day(),
		Year: now.Year(),
	}

	envDay := os.Getenv("AOC_DAY")
	if envDay != "" {
		convDay, err := strconv.Atoi(envDay)
		if err != nil {
			slog.Error("converting AOC_DAY environment variable",
				slog.Any("err", err),
				slog.String("raw", envDay))

			return TmplData{}, "", "", fmt.Errorf("converting AOC_DAY environment variable: %w", err)
		}

		td.Day = convDay
	}

	envYear := os.Getenv("AOC_YEAR")
	if envYear != "" {
		convYear, err := strconv.Atoi(envYear)
		if err != nil {
			slog.Error("converting AOC_YEAR environment variable",
				slog.Any("err", err),
				slog.String("raw", envYear))

			return TmplData{}, "", "", fmt.Errorf("converting AOC_YEAR environment variable: %w", err)
		}

		td.Year = convYear
	}

	dayLZ := fmt.Sprintf("%02d", td.Day)
	targetDirectory := filepath.Join(gitTop, strconv.Itoa(td.Year), "day"+dayLZ)

	return td, dayLZ, targetDirectory, nil
}
