package sys

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MinhTuLeHoang/minhthetus-cli/internal/config"
	"github.com/MinhTuLeHoang/minhthetus-cli/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var SizeCmd = &cobra.Command{
	Use:   "size",
	Short: "Lists the disk usage of all files and folders in the current directory.",
	Long: `Displays the allocated disk usage (matching du) of every entry (including hidden
files and folders) in the current working directory, sorted by size descending.
Symlinks are skipped, sparse files use real allocated blocks, and hardlinks are
counted once.`,
	Annotations: map[string]string{
		"title": "Directory Size",
	},
	Run: func(cmd *cobra.Command, args []string) {
		runSize()
	},
}

type sizeEntry struct {
	name      string
	size      int64
	isDir     bool
	isSymlink bool
}

type walkTask struct {
	path          string
	topLevelIndex int
}

type sizeScanResult struct {
	items            []sizeEntry
	totalFiles       int64
	totalDirs        int64
	totalSize        int64
	skippedSymlinks  int64
	dedupedHardlinks int64
}

type inodeTracker struct {
	mu   sync.Mutex
	seen map[inodeKey]bool
}

func newInodeTracker() *inodeTracker {
	return &inodeTracker{seen: make(map[inodeKey]bool)}
}

// markSeen returns true if this hardlink inode has not been counted yet.
func (t *inodeTracker) markSeen(key inodeKey) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.seen[key] {
		return false
	}
	t.seen[key] = true
	return true
}

func scanDirectorySizes(root string, numWorkers int) (sizeScanResult, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return sizeScanResult{}, err
	}

	if numWorkers < 1 {
		numWorkers = 4
	}

	sizes := make([]int64, len(entries))
	var wg sync.WaitGroup
	tasks := make(chan walkTask, 200000)
	tracker := newInodeTracker()

	var totalFiles int64
	var totalDirs int64
	var totalSize int64
	var skippedSymlinks int64
	var dedupedHardlinks int64

	accountFile := func(d fs.DirEntry, topLevelIndex int) {
		info, err := d.Info()
		if err != nil {
			return
		}
		bytes, key, isHardlink := actualFileDiskUsage(info)
		if isHardlink && !tracker.markSeen(key) {
			atomic.AddInt64(&dedupedHardlinks, 1)
			return
		}
		atomic.AddInt64(&totalFiles, 1)
		atomic.AddInt64(&sizes[topLevelIndex], bytes)
		atomic.AddInt64(&totalSize, bytes)
	}

	for workerID := 1; workerID <= numWorkers; workerID++ {
		go func(id int) {
			for task := range tasks {
				if config.IsDevMode {
					fmt.Printf("[DEBUG] worker%d: scanning %s\n", id, task.path)
				}
				subEntries, err := os.ReadDir(task.path)
				if err != nil {
					wg.Done()
					continue
				}
				for _, se := range subEntries {
					if se.Type()&os.ModeSymlink != 0 {
						atomic.AddInt64(&skippedSymlinks, 1)
						continue
					}
					fullPath := filepath.Join(task.path, se.Name())
					if se.IsDir() {
						atomic.AddInt64(&totalDirs, 1)
						wg.Add(1)
						newTask := walkTask{path: fullPath, topLevelIndex: task.topLevelIndex}
						select {
						case tasks <- newTask:
						default:
							go func(t walkTask) {
								tasks <- t
							}(newTask)
						}
					} else {
						accountFile(se, task.topLevelIndex)
					}
				}
				wg.Done()
			}
		}(workerID)
	}

	// Initialize the queue with top-level entries
	for i, e := range entries {
		if e.Type()&os.ModeSymlink != 0 {
			atomic.AddInt64(&skippedSymlinks, 1)
			continue
		}
		fullPath := filepath.Join(root, e.Name())
		if e.IsDir() {
			atomic.AddInt64(&totalDirs, 1)
			wg.Add(1)
			tasks <- walkTask{path: fullPath, topLevelIndex: i}
		} else {
			accountFile(e, i)
		}
	}

	wg.Wait()
	close(tasks)

	items := make([]sizeEntry, len(entries))
	for i, e := range entries {
		isLink := e.Type()&os.ModeSymlink != 0
		items[i] = sizeEntry{
			name:      e.Name(),
			size:      sizes[i],
			isDir:     !isLink && e.IsDir(),
			isSymlink: isLink,
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].size > items[j].size
	})

	return sizeScanResult{
		items:            items,
		totalFiles:       totalFiles,
		totalDirs:        totalDirs,
		totalSize:        totalSize,
		skippedSymlinks:  skippedSymlinks,
		dedupedHardlinks: dedupedHardlinks,
	}, nil
}

func runSize() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error getting current directory: %v\n", err)
		return
	}

	start := time.Now()

	numWorkers := runtime.NumCPU()
	if numWorkers < 4 {
		numWorkers = 4
	} else if numWorkers > 16 {
		numWorkers = 16
	}

	var result sizeScanResult
	var scanErr error
	title := fmt.Sprintf("Calculating disk usage using %d workers...", numWorkers)
	err = ui.RunWithSpinner(title, func() error {
		result, scanErr = scanDirectorySizes(cwd, numWorkers)
		return scanErr
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading directory: %v\n", err)
		return
	}

	elapsed := time.Since(start)
	roundedStr := elapsed.Round(time.Millisecond).String()
	timeStr := coloredDuration(roundedStr, elapsed)
	fmt.Printf("%s Calculated in %s (using %d workers)\n\n", ui.HourglassIcon, timeStr, numWorkers)

	var extraStats strings.Builder
	if result.skippedSymlinks > 0 {
		extraStats.WriteString(fmt.Sprintf("%s %s: %s\n",
			ui.BulletIcon, ui.BoldStyle.Render("Symlinks skipped"), ui.GrayStyle().Render(fmt.Sprintf("%d", result.skippedSymlinks))))
	}
	if result.dedupedHardlinks > 0 {
		extraStats.WriteString(fmt.Sprintf("%s %s: %s\n",
			ui.BulletIcon, ui.BoldStyle.Render("Hardlinks deduped"), ui.GrayStyle().Render(fmt.Sprintf("%d", result.dedupedHardlinks))))
	}

	statsStr := fmt.Sprintf(
		"📊 %s\n\n%s %s: %s\n%s %s: %s\n%s %s: %s\n%s",
		ui.BoldStyle.Render("SUMMARY (allocated disk usage)"),
		ui.BulletIcon, ui.BoldStyle.Render("Files"), ui.CyanStyle().Render(fmt.Sprintf("%d", result.totalFiles)),
		ui.BulletIcon, ui.BoldStyle.Render("Directory"), ui.CyanStyle().Render(fmt.Sprintf("%d", result.totalDirs)),
		ui.BulletIcon, ui.BoldStyle.Render("Total size"), coloredSize(formatSize(result.totalSize), result.totalSize),
		extraStats.String(),
	)
	fmt.Println(statsStr)

	header := ui.BoldStyle.Render(fmt.Sprintf("%-10s  %-6s  %s", "SIZE", "TYPE", "NAME"))
	fmt.Println(header)
	fmt.Println(ui.GrayStyle().Render(strings.Repeat("-", 50)))

	for _, item := range result.items {
		var kindStr, nameStr, sizeStr string

		// Pad raw strings first, then colorize — avoids ANSI codes breaking %-Ns alignment
		rawSize := fmt.Sprintf("%-10s", formatSize(item.size))
		sizeStr = coloredSize(rawSize, item.size)

		switch {
		case item.isSymlink:
			kindStr = ui.GrayStyle().Render(fmt.Sprintf("%-6s", "link"))
			nameStr = ui.GrayStyle().Render(item.name + " -> (symlink skipped)")
		case item.isDir:
			kindStr = ui.CyanStyle().Render(fmt.Sprintf("%-6s", "dir"))
			nameStr = ui.CyanStyle().Bold(true).Render(item.name + "/")
		default:
			kindStr = ui.GrayStyle().Render(fmt.Sprintf("%-6s", "file"))
			nameStr = item.name
		}
		fmt.Printf("%s  %s  %s\n", sizeStr, kindStr, nameStr)
	}
}

func calcDirSize(path string) int64 {
	var total int64
	tracker := newInodeTracker()
	filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return nil
			}
			bytes, key, isHardlink := actualFileDiskUsage(info)
			if isHardlink && !tracker.markSeen(key) {
				return nil
			}
			total += bytes
		}
		return nil
	})
	return total
}

func formatSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func coloredSize(s string, b int64) string {
	const mb = 1024 * 1024
	var style lipgloss.Style
	switch {
	case b >= 100*mb:
		style = ui.RedStyle()
	case b >= mb:
		style = ui.YellowStyle()
	default:
		style = ui.GreenStyle()
	}
	return style.Render(s)
}

func coloredDuration(s string, d time.Duration) string {
	var style lipgloss.Style
	switch {
	case d < 500*time.Millisecond:
		style = ui.GreenStyle()
	case d < 10*time.Second:
		style = ui.YellowStyle()
	default:
		style = ui.RedStyle()
	}
	return style.Render(s)
}
