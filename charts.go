package main

import (
	"fmt"
	"sort"
	"strings"
)

func GenerateHeatmap(hourlyDist map[int]int) string {
	var sb strings.Builder
	heatChars := " ▁▂▃▄▅▆▇█"

	maxVal := 0
	for _, v := range hourlyDist {
		if v > maxVal {
			maxVal = v
		}
	}

	if maxVal == 0 {
		maxVal = 1
	}

	sb.WriteString("    00 01 02 03 04 05 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20 21 22 23\n")
	sb.WriteString("    ────────────────────────────────────────────────────────────────────────\n")

	days := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	for day := 0; day < 7; day++ {
		sb.WriteString(fmt.Sprintf("%s │", days[day]))
		for hour := 0; hour < 24; hour++ {
			val := hourlyDist[hour] / 7
			idx := 0
			if val > 0 {
				idx = val * 8 / maxVal
				if idx > 8 {
					idx = 8
				}
			}
			sb.WriteString(fmt.Sprintf(" %c ", heatChars[idx]))
		}
		sb.WriteString("│\n")
	}

	sb.WriteString("    ────────────────────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("    Legend: Min: %d, Max: %d commits per hour\n", getMin(hourlyDist), getMax(hourlyDist)))

	return sb.String()
}

func GenerateBarChart(data map[string]int, title string, maxBars int) string {
	var sb strings.Builder

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if len(keys) > maxBars {
		keys = keys[len(keys)-maxBars:]
	}

	maxVal := 0
	for _, k := range keys {
		if data[k] > maxVal {
			maxVal = data[k]
		}
	}

	if maxVal == 0 {
		maxVal = 1
	}

	sb.WriteString(fmt.Sprintf("\n%s\n", title))
	sb.WriteString(strings.Repeat("─", 60) + "\n")

	maxKeyLen := 0
	for _, k := range keys {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}
	if maxKeyLen > 10 {
		maxKeyLen = 10
	}

	for _, k := range keys {
		val := data[k]
		barLen := (val * 40) / maxVal
		keyDisplay := k
		if len(keyDisplay) > maxKeyLen {
			keyDisplay = keyDisplay[:maxKeyLen]
		}
		sb.WriteString(fmt.Sprintf("%*s │ %s %d\n", maxKeyLen, keyDisplay, strings.Repeat("█", barLen), val))
	}

	return sb.String()
}

func GenerateSimpleBar(label string, value int, maxVal int) string {
	barLen := (value * 30) / maxVal
	return fmt.Sprintf("%-15s [%s] %d", label, strings.Repeat("█", barLen), value)
}

func getMax(m map[int]int) int {
	max := 0
	for _, v := range m {
		if v > max {
			max = v
		}
	}
	return max
}

func getMin(m map[int]int) int {
	min := 999999
	for _, v := range m {
		if v < min {
			min = v
		}
	}
	return min
}
