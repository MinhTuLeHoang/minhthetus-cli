package sys

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/MinhTuLeHoang/minhthetus-cli/internal/ui"
	"github.com/spf13/cobra"
)

var uninstallFlag bool

// CleanMyMacCmd represents the sys clean-my-mac command
var CleanMyMacCmd = &cobra.Command{
	Use:   "clean-my-mac",
	Short: "Cleans up macOS caches, dev libraries, old nvm Node versions, and System Data.",
	Long: `Runs the external npx mac-cleaner-cli tool, then optionally performs a deeper
built-in scan for developer library caches, old nvm Node.js versions, and System Data
hotspots in ~/ and ~/Library/.`,
	Annotations: map[string]string{
		"title": "Clean My Mac",
	},
	Run: func(cmd *cobra.Command, args []string) {
		runCleanMyMac()
	},
}

func init() {
	CleanMyMacCmd.Flags().BoolVarP(&uninstallFlag, "uninstall", "u", false, "Uninstall mac-cleaner-cli configurations")
}

func runCleanMyMac() {
	if uninstallFlag {
		if err := runExternalMacCleaner(true); err != nil {
			fmt.Printf("\n%s %s\n", ui.ErrorIcon, ui.RedStyle().Render(fmt.Sprintf("Failed to run clean-mac command: %v", err)))
			os.Exit(1)
		}
		fmt.Printf("\n%s %s\n", ui.CheckIcon, ui.GreenStyle().Render("Uninstall task completed successfully."))
		return
	}

	externalErr := runExternalMacCleaner(false)
	if externalErr != nil {
		fmt.Printf("\n%s %s\n", ui.ErrorIcon, ui.RedStyle().Render(fmt.Sprintf("External mac-cleaner-cli failed: %v", externalErr)))
	}

	fmt.Println()
	deeper, err := ui.ConfirmWithDefault("Would you like to run a deeper scan for dev caches, old nvm Node versions, and System Data hotspots?", 0, false, true)
	if err != nil {
		if externalErr != nil {
			os.Exit(1)
		}
		return
	}
	if deeper {
		runBuiltInScanAndClean()
		return
	}

	if externalErr != nil {
		os.Exit(1)
	}
	fmt.Printf("\n%s %s\n", ui.CheckIcon, ui.GreenStyle().Render("System cleanup task completed successfully."))
}

func runBuiltInScanAndClean() {
	cfg, err := defaultScanConfig()
	if err != nil {
		fmt.Printf("%s %s\n", ui.ErrorIcon, ui.RedStyle().Render(fmt.Sprintf("Failed to resolve home directory: %v", err)))
		os.Exit(1)
	}

	runPnpmStorePrune(cfg.NVMDir)

	var report scanReport
	_ = ui.RunWithSpinner("Scanning developer caches, nvm versions, and System Data hotspots...", func() error {
		report = runSystemScan(cfg)
		return nil
	})

	printScanReport(report, cfg.MinBytes)

	var cleanable []cleanupTarget
	for _, t := range report.Targets {
		if t.RemoveMode != removeNone {
			cleanable = append(cleanable, t)
		}
	}

	if len(cleanable) == 0 {
		fmt.Printf("\n%s Nothing selectable to clean above %s.\n", ui.CheckIcon, formatSize(cfg.MinBytes))
		return
	}

	options := make([]string, len(cleanable))
	preselected := make([]bool, len(cleanable))
	for i, t := range cleanable {
		tag := "SAFE"
		if t.Risk == riskCaution {
			tag = "CAUTION"
		}
		options[i] = fmt.Sprintf("%-9s [%-7s] %-12s %s", formatSize(t.Size), tag, t.Category, t.Name)
		preselected[i] = t.Risk == riskSafe
	}

	fmt.Println()
	selected, err := ui.MultiChoose("Select items to clean (CAUTION items are unchecked by default):", options, preselected, 0)
	if err != nil {
		fmt.Printf("%s Built-in cleanup canceled.\n", ui.InfoIcon)
		return
	}

	var chosen []cleanupTarget
	var totalSelected int64
	for i, ok := range selected {
		if ok {
			chosen = append(chosen, cleanable[i])
			totalSelected += cleanable[i].Size
		}
	}

	if len(chosen) == 0 {
		fmt.Printf("%s No items selected.\n", ui.InfoIcon)
		return
	}

	confirmMsg := fmt.Sprintf("Delete %d selected item(s) (~%s)?", len(chosen), formatSize(totalSelected))
	confirmed, err := ui.ConfirmWithDefault(confirmMsg, 0, false, false)
	if err != nil || !confirmed {
		fmt.Printf("%s Deletion canceled.\n", ui.InfoIcon)
		return
	}

	var totalFreed int64
	var failedCount int
	for _, t := range chosen {
		fmt.Printf("%s Cleaning %s (%s)...\n", ui.HourglassIcon, t.Name, formatSize(t.Size))
		freed, err := deleteCleanupTarget(t)
		totalFreed += freed
		if err != nil {
			failedCount++
			fmt.Printf("  %s Partial/failed: %v\n", ui.ErrorIcon, err)
		} else {
			fmt.Printf("  %s Freed ~%s\n", ui.CheckIcon, formatSize(freed))
		}
	}

	fmt.Printf("\n%s %s\n", ui.CheckIcon, ui.GreenStyle().Render(
		fmt.Sprintf("Built-in cleanup finished. Freed ~%s (%d warning(s)).", formatSize(totalFreed), failedCount)))
}

func runExternalMacCleaner(uninstall bool) error {
	fmt.Printf("%s Checking and configuring environment...\n", ui.HourglassIcon)

	script := `
if [ -z "$NVM_DIR" ]; then
	export NVM_DIR="$HOME/.nvm"
fi

if [ -s "$NVM_DIR/nvm.sh" ]; then
	. "$NVM_DIR/nvm.sh"
fi

get_node_major() {
	if ! type node >/dev/null 2>&1; then
		echo 0
		return
	fi
	local version
	version=$(node -v 2>/dev/null)
	echo "${version#v}" | cut -d. -f1
}

# If nvm is available, try using 'node' alias (the latest installed Node version)
if type nvm >/dev/null 2>&1; then
	nvm use node >/dev/null 2>&1
fi

MAJOR=$(get_node_major)

if [ "$MAJOR" -lt 20 ]; then
	if type nvm >/dev/null 2>&1; then
		echo "Current active Node version ($MAJOR) is less than 20."
		echo "Attempting to install and use the latest Node version via nvm..."
		nvm install node
		nvm use node
	else
		echo "Node version ($MAJOR) is less than 20, and nvm is not found."
		echo "Please install Node.js version 20 or higher."
		exit 1
	fi
fi

MAJOR=$(get_node_major)
if [ "$MAJOR" -lt 20 ]; then
	echo "Failed to activate Node.js >= 20. Current version is $MAJOR."
	exit 1
fi

printf "Active Node version: \033[32m%s\033[0m\n" "$(node -v)"
echo "Executing mac-cleaner-cli..."

if [ "$1" = "uninstall" ]; then
	npx mac-cleaner-cli uninstall
else
	npx mac-cleaner-cli
fi
`

	var arg string
	if uninstall {
		arg = "uninstall"
	}

	execCmd := exec.Command("bash", "-c", script, "--", arg)
	execCmd.Env = os.Environ()
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Stdin = os.Stdin

	return execCmd.Run()
}
