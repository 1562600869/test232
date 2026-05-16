package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "analyze":
		runAnalyzeCmd()
	case "watch":
		runWatchCmd()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func runAnalyzeCmd() {
	repos := ""
	output := "report.html"

	for i := 2; i < len(os.Args); i++ {
		if os.Args[i] == "--repo" && i+1 < len(os.Args) {
			repos = os.Args[i+1]
			i++
		} else if os.Args[i] == "--output" && i+1 < len(os.Args) {
			output = os.Args[i+1]
			i++
		}
	}

	if repos == "" {
		fmt.Println("Error: --repo is required")
		printUsage()
		os.Exit(1)
	}

	runAnalyze(repos, output)
}

func runWatchCmd() {
	repo := "."
	interval := 30

	for i := 2; i < len(os.Args); i++ {
		if os.Args[i] == "--repo" && i+1 < len(os.Args) {
			repo = os.Args[i+1]
			i++
		} else if os.Args[i] == "--interval" && i+1 < len(os.Args) {
			fmt.Sscanf(os.Args[i+1], "%d", &interval)
			i++
		}
	}

	runWatch(repo, interval)
}

func printUsage() {
	fmt.Println("Developer Productivity Analyzer")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  go run main.go analyze --repo /path/to/repo [--output report.html]")
	fmt.Println("  go run main.go watch --repo /path/to/repo [--interval seconds]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  analyze  Analyze Git repository and generate report")
	fmt.Println("  watch    Monitor repository for new commits")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  --repo      Path to Git repository (comma separated for multiple)")
	fmt.Println("  --output    Output HTML report file (default: report.html)")
	fmt.Println("  --interval  Watch interval in seconds (default: 30)")
}

func runAnalyze(repos string, output string) {
	repoPaths := strings.Split(repos, ",")
	var analyses []RepoAnalysis

	for _, repoPath := range repoPaths {
		repoPath = strings.TrimSpace(repoPath)
		fmt.Printf("Analyzing repository: %s...\n", repoPath)

		result, err := GetCommits(repoPath)
		if err != nil {
			fmt.Printf("Error getting commits for %s: %v\n", repoPath, err)
			continue
		}

		fmt.Printf("Found %d commits\n", len(result.Commits))
		analysis := AnalyzeRepository(repoPath, result.Commits)
		analyses = append(analyses, analysis)
	}

	fmt.Printf("\nGenerating HTML report: %s...\n", output)
	err := GenerateHTMLReport(analyses, output)
	if err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n🎉 Analysis complete! Report generated successfully.")
	fmt.Printf("📊 Total repositories analyzed: %d\n", len(analyses))
	for _, ra := range analyses {
		fmt.Printf("   - %s: %d commits, Productivity Score: %.1f\n", ra.RepoName, ra.TotalCommits, ra.Productivity.TotalScore)
	}
}

func runWatch(repoPath string, interval int) {
	fmt.Printf("👀 Watching repository: %s\n", repoPath)
	fmt.Printf("⏰ Checking every %d seconds...\n", interval)
	fmt.Println("Press Ctrl+C to stop watching")

	lastHash, err := GetLatestCommitHash(repoPath)
	if err != nil {
		fmt.Printf("Error getting initial commit hash: %v\n", err)
		return
	}
	fmt.Printf("📍 Starting at commit: %s\n", lastHash[:12])

	for {
		time.Sleep(time.Duration(interval) * time.Second)

		currentHash, err := GetLatestCommitHash(repoPath)
		if err != nil {
			fmt.Printf("Error checking for new commits: %v\n", err)
			continue
		}

		if currentHash != lastHash {
			fmt.Println("\n🚀 New commit detected!")
			fmt.Println(strings.Repeat("=", 60))

			result, err := GetCommits(repoPath)
			if err == nil && len(result.Commits) > 0 {
				latest := result.Commits[0]
				fmt.Printf("📝 Commit: %s\n", latest.Hash[:12])
				fmt.Printf("👤 Author: %s\n", latest.Author)
				fmt.Printf("📅 Date: %s\n", latest.Date.Format("2006-01-02 15:04:05"))
				fmt.Printf("💬 Subject: %s\n", latest.Subject)
				fmt.Printf("📁 Files changed: %d\n", len(latest.Files))
				fmt.Printf("➕ Lines added: %d\n", latest.LinesAdd)
				fmt.Printf("➖ Lines deleted: %d\n", latest.LinesDel)
			}
			fmt.Println(strings.Repeat("=", 60))

			lastHash = currentHash
		}
	}
}
