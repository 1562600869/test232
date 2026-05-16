package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type RepoAnalysis struct {
	RepoName       string
	Commits        []Commit
	TotalCommits   int
	TotalLinesAdd  int
	TotalLinesDel  int
	Authors        map[string]int

	DailyCommits   map[string]int
	WeeklyCommits  map[string]int
	MonthlyCommits map[string]int

	HourlyDist     map[int]int
	WeekdayDist    map[int]int

	FileTypeStats  map[string]FileTypeStat
	CommitQuality  CommitQualityStats
	Productivity   ProductivityScore
}

type FileTypeStat struct {
	Count    int
	Added    int
	Deleted  int
}

type CommitQualityStats struct {
	AvgLength      float64
	HasBodyRatio   float64
	HasPrefixRatio float64
	OverallScore   float64
}

type ProductivityScore struct {
	TotalScore    float64
	Frequency     float64
	CodeVolume    float64
	Quality       float64
	Consistency   float64
}

func AnalyzeRepository(repoPath string, commits []Commit) RepoAnalysis {
	repoName := filepath.Base(repoPath)
	
	ra := RepoAnalysis{
		RepoName:       repoName,
		Commits:        commits,
		TotalCommits:   len(commits),
		Authors:        make(map[string]int),
		DailyCommits:   make(map[string]int),
		WeeklyCommits:  make(map[string]int),
		MonthlyCommits: make(map[string]int),
		HourlyDist:     make(map[int]int),
		WeekdayDist:    make(map[int]int),
		FileTypeStats:  make(map[string]FileTypeStat),
	}

	for _, commit := range commits {
		ra.Authors[commit.Author]++
		ra.TotalLinesAdd += commit.LinesAdd
		ra.TotalLinesDel += commit.LinesDel

		dateStr := commit.Date.Format("2006-01-02")
		ra.DailyCommits[dateStr]++

		year, week := commit.Date.ISOWeek()
		weekStr := fmt.Sprintf("%d-W%02d", year, week)
		ra.WeeklyCommits[weekStr]++

		monthStr := commit.Date.Format("2006-01")
		ra.MonthlyCommits[monthStr]++

		localTime := commit.Date.In(commit.Date.Location())
		ra.HourlyDist[localTime.Hour()]++
		ra.WeekdayDist[int(localTime.Weekday())]++

		for _, file := range commit.Files {
			ext := getFileType(file.Filename)
			stat := ra.FileTypeStats[ext]
			stat.Count++
			stat.Added += file.Added
			stat.Deleted += file.Deleted
			ra.FileTypeStats[ext] = stat
		}
	}

	ra.CommitQuality = calculateCommitQuality(commits)
	ra.Productivity = calculateProductivityScore(ra)

	return ra
}

func getFileType(filename string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		return "no-ext"
	}
	return strings.ToLower(ext)
}

func calculateCommitQuality(commits []Commit) CommitQualityStats {
	if len(commits) == 0 {
		return CommitQualityStats{}
	}

	totalLength := 0
	hasBodyCount := 0
	hasPrefixCount := 0
	prefixes := []string{"feat:", "fix:", "docs:", "style:", "refactor:", "test:", "chore:", "build:", "ci:", "perf:"}

	for _, commit := range commits {
		totalLength += len(commit.Subject)
		if commit.Body != "" {
			hasBodyCount++
		}
		lowerSubject := strings.ToLower(commit.Subject)
		for _, prefix := range prefixes {
			if strings.HasPrefix(lowerSubject, prefix) {
				hasPrefixCount++
				break
			}
		}
	}

	n := float64(len(commits))
	avgLength := float64(totalLength) / n
	hasBodyRatio := float64(hasBodyCount) / n
	hasPrefixRatio := float64(hasPrefixCount) / n

	lengthScore := min(1.0, avgLength/50.0)
	overallScore := (lengthScore*0.4 + hasBodyRatio*0.3 + hasPrefixRatio*0.3) * 100

	return CommitQualityStats{
		AvgLength:      avgLength,
		HasBodyRatio:   hasBodyRatio,
		HasPrefixRatio: hasPrefixRatio,
		OverallScore:   overallScore,
	}
}

func calculateProductivityScore(ra RepoAnalysis) ProductivityScore {
	if ra.TotalCommits == 0 {
		return ProductivityScore{}
	}

	frequencyScore := min(100.0, float64(ra.TotalCommits)*2)

	totalLines := ra.TotalLinesAdd + ra.TotalLinesDel
	volumeScore := min(100.0, float64(totalLines)/100.0)

	qualityScore := ra.CommitQuality.OverallScore

	consistencyScore := calculateConsistency(ra)

	totalScore := frequencyScore*0.3 + volumeScore*0.25 + qualityScore*0.25 + consistencyScore*0.2

	return ProductivityScore{
		TotalScore:  totalScore,
		Frequency:   frequencyScore,
		CodeVolume:  volumeScore,
		Quality:     qualityScore,
		Consistency: consistencyScore,
	}
}

func calculateConsistency(ra RepoAnalysis) float64 {
	if len(ra.DailyCommits) == 0 {
		return 0
	}

	var values []int
	for _, v := range ra.DailyCommits {
		values = append(values, v)
	}

	if len(values) < 2 {
		return 50
	}

	mean := 0.0
	for _, v := range values {
		mean += float64(v)
	}
	mean /= float64(len(values))

	variance := 0.0
	for _, v := range values {
		variance += (float64(v) - mean) * (float64(v) - mean)
	}
	variance /= float64(len(values))

	stdDev := sqrt(variance)
	cv := stdDev / mean
	if cv < 0.5 {
		return 100
	} else if cv < 1.0 {
		return 80
	} else if cv < 1.5 {
		return 60
	} else if cv < 2.0 {
		return 40
	}
	return 20
}

func SortedFileTypes(stats map[string]FileTypeStat) []string {
	types := make([]string, 0, len(stats))
	for t := range stats {
		types = append(types, t)
	}
	sort.Slice(types, func(i, j int) bool {
		return stats[types[i]].Count > stats[types[j]].Count
	})
	return types
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func sqrt(x float64) float64 {
	z := 1.0
	for i := 0; i < 10; i++ {
		z -= (z*z - x) / (2 * z)
	}
	return z
}
