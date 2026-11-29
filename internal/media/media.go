package media

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func ProbeMedia(path string) (int64, float64) {
	var sizeBytes int64
	if info, err := os.Stat(path); err == nil {
		sizeBytes = info.Size()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(
		ctx, "ffprobe", "-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", path,
	)
	out, err := cmd.Output()
	if err != nil {
		return sizeBytes, 0
	}
	dur, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return sizeBytes, 0
	}
	return sizeBytes, dur
}

func ExtractWav16k(ctx context.Context, inputPath, outWav string) error {
	cmd := exec.CommandContext(
		ctx, "ffmpeg", "-y", "-nostdin", "-i", inputPath,
		"-vn", "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", outWav,
	)
	return cmd.Run()
}

func FormatSize(bytesVal int64) string {
	switch {
	case bytesVal < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(bytesVal)/1024.0)
	case bytesVal < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(bytesVal)/(1024.0*1024.0))
	default:
		return fmt.Sprintf("%.2f GB", float64(bytesVal)/(1024.0*1024.0*1024.0))
	}
}

func FormatTime(seconds float64) string {
	if seconds <= 0 {
		return "--:--"
	}
	total := int(seconds)
	hrs := total / 3600
	mins := (total % 3600) / 60
	secs := total % 60
	if hrs > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hrs, mins, secs)
	}
	return fmt.Sprintf("%02d:%02d", mins, secs)
}

func FormatSubtitleTime(seconds float64, sep string) string {
	totalMs := int64(math.Round(seconds * 1000))
	if totalMs < 0 {
		totalMs = 0
	}
	hrs := totalMs / 3600000
	rem := totalMs % 3600000
	mins := rem / 60000
	rem %= 60000
	secs := rem / 1000
	ms := rem % 1000
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", hrs, mins, secs, sep, ms)
}

type Cue struct {
	Start float64
	End   float64
	Text  string
}

func SplitSubtitleCues(text string, start, end float64, maxChars, maxLines int) []Cue {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []Cue{{Start: start, End: end, Text: ""}}
	}
	if maxChars <= 0 {
		maxChars = 42
	}

	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) <= maxChars {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)

	if maxLines <= 0 || len(lines) <= maxLines {
		return []Cue{{Start: start, End: end, Text: strings.Join(lines, "\n")}}
	}

	var chunks []string
	for i := 0; i < len(lines); i += maxLines {
		endIdx := i + maxLines
		if endIdx > len(lines) {
			endIdx = len(lines)
		}
		chunks = append(chunks, strings.Join(lines[i:endIdx], "\n"))
	}

	totalChars := 0
	for _, c := range chunks {
		totalChars += len(c)
	}
	if totalChars == 0 {
		totalChars = 1
	}

	dur := math.Max(0, end-start)
	cues := make([]Cue, 0, len(chunks))
	curStart := start
	for i, c := range chunks {
		curEnd := end
		if i < len(chunks)-1 {
			curEnd = curStart + dur*(float64(len(c))/float64(totalChars))
		}
		cues = append(cues, Cue{Start: curStart, End: curEnd, Text: c})
		curStart = curEnd
	}
	return cues
}

var (
	prevCPUIdle  uint64
	prevCPUTotal uint64
)

func readCPUPercent() float64 {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	line := strings.SplitN(string(raw), "\n", 2)[0]
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return 0
	}
	var total, idle uint64
	for i, f := range fields[1:] {
		v, _ := strconv.ParseUint(f, 10, 64)
		total += v
		if i == 3 || i == 4 {
			idle += v
		}
	}
	diffTotal := total - prevCPUTotal
	diffIdle := idle - prevCPUIdle
	prevCPUTotal = total
	prevCPUIdle = idle
	if diffTotal == 0 {
		return 0
	}
	return (float64(diffTotal-diffIdle) / float64(diffTotal)) * 100.0
}

func readCPUTemp() (float64, bool) {
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	for _, z := range zones {
		raw, err := os.ReadFile(z)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		if err == nil && v > 0 {
			if v > 200 {
				v /= 1000.0
			}
			return v, true
		}
	}
	return 0, false
}

func readGPUTelemetry() string {
	if _, err := exec.LookPath("nvidia-smi"); err != nil {
		return "GPU N/A"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=utilization.gpu,memory.used,memory.total", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return "GPU N/A"
	}
	line := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
	parts := strings.Split(line, ",")
	if len(parts) < 3 {
		return "GPU N/A"
	}
	util, _ := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	usedMB, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	totMB, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	return fmt.Sprintf("GPU %.0f%% (%.1f/%.1f GB)", util, usedMB/1024.0, totMB/1024.0)
}

func GetSystemTelemetry() string {
	cpuPct := readCPUPercent()
	cpuStr := fmt.Sprintf("CPU %.1f%%", cpuPct)
	if temp, ok := readCPUTemp(); ok {
		cpuStr = fmt.Sprintf("CPU %.1f%% (%.0f°C)", cpuPct, temp)
	}

	gpuStr := readGPUTelemetry()

	var memTotalKB, memAvailKB float64
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "MemTotal:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					memTotalKB, _ = strconv.ParseFloat(f[1], 64)
				}
			} else if strings.HasPrefix(line, "MemAvailable:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					memAvailKB, _ = strconv.ParseFloat(f[1], 64)
				}
			}
		}
	}
	ramUsedGB := (memTotalKB - memAvailKB) / (1024.0 * 1024.0)
	ramTotGB := memTotalKB / (1024.0 * 1024.0)
	ramPct := 0.0
	if memTotalKB > 0 {
		ramPct = ((memTotalKB - memAvailKB) / memTotalKB) * 100.0
	}
	ramStr := fmt.Sprintf("RAM %.1f/%.1f GB (%.0f%%)", ramUsedGB, ramTotGB, ramPct)

	var stat syscall.Statfs_t
	diskStr := "Disk N/A"
	if err := syscall.Statfs("/", &stat); err == nil {
		totBytes := float64(stat.Blocks) * float64(stat.Bsize)
		freeBytes := float64(stat.Bavail) * float64(stat.Bsize)
		usedBytes := totBytes - freeBytes
		diskPct := 0.0
		if totBytes > 0 {
			diskPct = (usedBytes / totBytes) * 100.0
		}
		diskStr = fmt.Sprintf("Disk %.0f/%.0f GB (%.0f%%)", usedBytes/(1024*1024*1024), totBytes/(1024*1024*1024), diskPct)
	}

	return fmt.Sprintf("%s | %s | %s | %s", cpuStr, gpuStr, ramStr, diskStr)
}
