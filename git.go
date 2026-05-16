package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Commit struct {
	Hash      string
	Author    string
	Date      time.Time
	Subject   string
	Body      string
	Files     []FileChange
	LinesAdd  int
	LinesDel  int
}

type FileChange struct {
	Filename string
	Added    int
	Deleted  int
}

type GitResult struct {
	Commits   []Commit
	HasTimedOut bool
}

func runGitCommand(ctx context.Context, repoPath string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = repoPath
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git command failed: %v, output: %s", err, out.String())
	}
	return out.String(), nil
}

func GetCommits(repoPath string) (GitResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	format := "--format=COMMIT:%H|%an|%cd|%s%n%B|||END_COMMIT|||"
	output, err := runGitCommand(ctx, repoPath, "log", "--numstat", "--date=format:%a %b %d %H:%M:%S %Y %z", format)
	
	hasTimedOut := ctx.Err() == context.DeadlineExceeded
	if hasTimedOut {
		fmt.Println("分析已超时，结果为部分数据")
	} else if err != nil {
		return GitResult{}, err
	}

	var commits []Commit
	scanner := bufio.NewScanner(strings.NewReader(output))
	var currentCommit *Commit
	var inBody bool
	var bodyBuffer strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "COMMIT:") {
			if currentCommit != nil {
				currentCommit.Body = strings.TrimSpace(bodyBuffer.String())
				commits = append(commits, *currentCommit)
			}
			bodyBuffer.Reset()
			inBody = false

			parts := strings.SplitN(line[7:], "|", 4)
			if len(parts) < 4 {
				continue
			}
			date, _ := time.Parse("Mon Jan 2 15:04:05 2006 -0700", parts[2])
			currentCommit = &Commit{
				Hash:    parts[0],
				Author:  parts[1],
				Date:    date,
				Subject: parts[3],
			}
			inBody = true
			continue
		}

		if strings.Contains(line, "|||END_COMMIT|||") {
			inBody = false
			continue
		}

		if inBody && currentCommit != nil {
			if strings.TrimSpace(line) != "" {
				bodyBuffer.WriteString(line + "\n")
			}
			continue
		}

		if currentCommit != nil && strings.TrimSpace(line) != "" {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				added, _ := strconv.Atoi(parts[0])
				deleted, _ := strconv.Atoi(parts[1])
				filename := parts[2]
				currentCommit.Files = append(currentCommit.Files, FileChange{
					Filename: filename,
					Added:    added,
					Deleted:  deleted,
				})
				currentCommit.LinesAdd += added
				currentCommit.LinesDel += deleted
			}
		}
	}

	if currentCommit != nil {
		currentCommit.Body = strings.TrimSpace(bodyBuffer.String())
		commits = append(commits, *currentCommit)
	}

	return GitResult{
		Commits:     commits,
		HasTimedOut: hasTimedOut,
	}, scanner.Err()
}

func GetLatestCommitHash(repoPath string) (string, error) {
	output, err := runGitCommand(context.Background(), repoPath, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}
