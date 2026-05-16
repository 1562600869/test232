package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func GenerateHTMLReport(analyses []RepoAnalysis, outputPath string) error {
	var sb strings.Builder

	sb.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Developer Productivity Analysis Report</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Courier New', monospace; background: #1a1a2e; color: #eee; padding: 20px; line-height: 1.6; }
        h1, h2, h3 { color: #4cc9f0; margin-bottom: 20px; }
        h1 { text-align: center; border-bottom: 2px solid #4cc9f0; padding-bottom: 10px; }
        h2 { margin-top: 40px; border-bottom: 1px solid #4361ee; padding-bottom: 5px; }
        .repo-section { background: #16213e; padding: 20px; border-radius: 10px; margin-bottom: 30px; }
        .repo-title { color: #f72585; font-size: 1.5em; margin-bottom: 15px; }
        .summary-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .stat-card { background: #0f3460; padding: 15px; border-radius: 8px; text-align: center; }
        .stat-value { font-size: 2em; font-weight: bold; color: #4cc9f0; }
        .stat-label { color: #888; font-size: 0.9em; }
        pre { background: #0f0f23; padding: 15px; border-radius: 8px; overflow-x: auto; border: 1px solid #333; margin: 10px 0; }
        table { width: 100%; border-collapse: collapse; margin: 15px 0; background: #0f3460; border-radius: 8px; overflow: hidden; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #1a1a2e; }
        th { background: #4361ee; color: white; font-weight: bold; }
        tr:hover { background: #1a1a2e; }
        .comparison-table th { text-align: center; }
        .comparison-table td { text-align: center; }
        .score-high { color: #4ade80; font-weight: bold; }
        .score-medium { color: #facc15; font-weight: bold; }
        .score-low { color: #f87171; font-weight: bold; }
        .progress-bar { background: #1a1a2e; height: 20px; border-radius: 10px; overflow: hidden; }
        .progress-fill { height: 100%; border-radius: 10px; transition: width 0.3s; }
        .footer { text-align: center; margin-top: 50px; color: #666; padding-top: 20px; border-top: 1px solid #333; }
    </style>
</head>
<body>
`)

	sb.WriteString(fmt.Sprintf("<h1>🚀 Developer Productivity Analysis Report</h1>"))
	sb.WriteString(fmt.Sprintf("<p style=\"text-align: center; color: #888; margin-bottom: 30px;\">Generated on %s</p>", time.Now().Format("2006-01-02 15:04:05")))

	if len(analyses) > 1 {
		sb.WriteString("<h2>📊 Multi-Repository Comparison</h2>")
		sb.WriteString("<table id=\"comparison-table\" class=\"comparison-table\">")
		sb.WriteString("<tr><th>Repository</th><th>Commits</th><th>Lines Added</th><th>Lines Deleted</th><th>Commit Quality</th><th>Productivity Score</th></tr>")

		for _, ra := range analyses {
			scoreClass := "score-medium"
			if ra.Productivity.TotalScore >= 70 {
				scoreClass = "score-high"
			} else if ra.Productivity.TotalScore < 40 {
				scoreClass = "score-low"
			}
			sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td>%.1f</td><td class=\"%s\">%.1f</td></tr>",
				ra.RepoName, ra.TotalCommits, ra.TotalLinesAdd, ra.TotalLinesDel,
				ra.CommitQuality.OverallScore, scoreClass, ra.Productivity.TotalScore))
		}
		sb.WriteString("</table>")
	}

	for repoIdx, ra := range analyses {
		sb.WriteString(fmt.Sprintf("<div id=\"repo-section-%d\" class=\"repo-section\">", repoIdx))
		sb.WriteString(fmt.Sprintf("<div class=\"repo-title\">📦 Repository: %s</div>", ra.RepoName))

		sb.WriteString("<div class=\"summary-grid\">")
		sb.WriteString(fmt.Sprintf("<div class=\"stat-card\"><div class=\"stat-value\">%d</div><div class=\"stat-label\">Total Commits</div></div>", ra.TotalCommits))
		sb.WriteString(fmt.Sprintf("<div class=\"stat-card\"><div class=\"stat-value\">%d</div><div class=\"stat-label\">Lines Added</div></div>", ra.TotalLinesAdd))
		sb.WriteString(fmt.Sprintf("<div class=\"stat-card\"><div class=\"stat-value\">%d</div><div class=\"stat-label\">Lines Deleted</div></div>", ra.TotalLinesDel))
		sb.WriteString(fmt.Sprintf("<div class=\"stat-card\"><div class=\"stat-value\">%d</div><div class=\"stat-label\">Authors</div></div>", len(ra.Authors)))
		sb.WriteString("</div>")

		sb.WriteString("<h3>🏆 Productivity Score</h3>")
		sb.WriteString(fmt.Sprintf("<div id=\"productivity-score-%d\" style=\"background: #0f3460; padding: 20px; border-radius: 8px; margin-bottom: 20px;\">", repoIdx))
		sb.WriteString(fmt.Sprintf("<div style=\"font-size: 3em; font-weight: bold; text-align: center; color: #4cc9f0; margin-bottom: 20px;\">%.1f / 100</div>", ra.Productivity.TotalScore))
		sb.WriteString(fmt.Sprintf("<table id=\"productivity-table-%d\" style=\"margin: 0;\">", repoIdx))
		sb.WriteString(fmt.Sprintf("<tr><td>Frequency</td><td><div class=\"progress-bar\"><div class=\"progress-fill\" style=\"width: %.1f%%; background: #4ade80;\"></div></div></td><td>%.1f</td></tr>", ra.Productivity.Frequency, ra.Productivity.Frequency))
		sb.WriteString(fmt.Sprintf("<tr><td>Code Volume</td><td><div class=\"progress-bar\"><div class=\"progress-fill\" style=\"width: %.1f%%; background: #facc15;\"></div></div></td><td>%.1f</td></tr>", ra.Productivity.CodeVolume, ra.Productivity.CodeVolume))
		sb.WriteString(fmt.Sprintf("<tr><td>Quality</td><td><div class=\"progress-bar\"><div class=\"progress-fill\" style=\"width: %.1f%%; background: #f72585;\"></div></div></td><td>%.1f</td></tr>", ra.Productivity.Quality, ra.Productivity.Quality))
		sb.WriteString(fmt.Sprintf("<tr><td>Consistency</td><td><div class=\"progress-bar\"><div class=\"progress-fill\" style=\"width: %.1f%%; background: #4361ee;\"></div></div></td><td>%.1f</td></tr>", ra.Productivity.Consistency, ra.Productivity.Consistency))
		sb.WriteString("</table></div>")

		sb.WriteString("<h3>⏰ Commit Time Heatmap</h3>")
		sb.WriteString(fmt.Sprintf("<pre id=\"heatmap-%d\">"+GenerateHeatmap(ra.HourlyDist)+"</pre>", repoIdx))

		sb.WriteString("<h3>📈 Monthly Commit Trend</h3>")
		sb.WriteString(fmt.Sprintf("<pre id=\"barchart-%d\">"+GenerateBarChart(ra.MonthlyCommits, "Monthly Commits", 12)+"</pre>", repoIdx))

		sb.WriteString("<h3>📝 Commit Message Quality</h3>")
		sb.WriteString(fmt.Sprintf("<div id=\"quality-section-%d\" style=\"background: #0f3460; padding: 20px; border-radius: 8px;\">", repoIdx))
		sb.WriteString(fmt.Sprintf("<p><strong>Overall Quality Score:</strong> %.1f / 100</p>", ra.CommitQuality.OverallScore))
		sb.WriteString(fmt.Sprintf("<p><strong>Average Subject Length:</strong> %.1f characters</p>", ra.CommitQuality.AvgLength))
		sb.WriteString(fmt.Sprintf("<p><strong>With Body:</strong> %.1f%%</p>", ra.CommitQuality.HasBodyRatio*100))
		sb.WriteString(fmt.Sprintf("<p><strong>With Type Prefix:</strong> %.1f%%</p>", ra.CommitQuality.HasPrefixRatio*100))
		sb.WriteString("</div>")

		sb.WriteString("<h3>📂 File Type Changes</h3>")
		sb.WriteString(fmt.Sprintf("<table id=\"filetype-table-%d\">", repoIdx))
		sb.WriteString("<tr><th>File Type</th><th>Changes</th><th>Lines Added</th><th>Lines Deleted</th></tr>")
		sortedTypes := SortedFileTypes(ra.FileTypeStats)
		for i, ext := range sortedTypes {
			if i >= 10 {
				break
			}
			stat := ra.FileTypeStats[ext]
			sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td></tr>", ext, stat.Count, stat.Added, stat.Deleted))
		}
		sb.WriteString("</table>")

		sb.WriteString("<h3>👥 Top Authors</h3>")
		sb.WriteString(fmt.Sprintf("<table id=\"authors-table-%d\">", repoIdx))
		sb.WriteString("<tr><th>Author</th><th>Commits</th></tr>")
		authors := make([]string, 0, len(ra.Authors))
		for a := range ra.Authors {
			authors = append(authors, a)
		}
		sort.Slice(authors, func(i, j int) bool {
			return ra.Authors[authors[i]] > ra.Authors[authors[j]]
		})
		for i, author := range authors {
			if i >= 10 {
				break
			}
			sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%d</td></tr>", author, ra.Authors[author]))
		}
		sb.WriteString("</table>")

		sb.WriteString("</div>")
	}

	sb.WriteString(`
<div class="footer">
    <p>Developer Productivity Analyzer - Built with Go Standard Library</p>
</div>
</body>
</html>
`)

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(sb.String())
	return err
}
