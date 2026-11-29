package git

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	internalgit "github.com/MinhTuLeHoang/minhthetus-cli/internal/git"
	"github.com/MinhTuLeHoang/minhthetus-cli/internal/ui"
	"github.com/spf13/cobra"
)

var (
	patchInc bool
	minorInc bool
	majorInc bool
	message  string
	reconfig bool
)

var TagDevStgCmd = &cobra.Command{
	Use:     "tag-auto",
	Aliases: []string{"tag-dev-stg"},
	Short:   "Dynamically manage, validate, create, and independently push deployment tags.",
	Long: `Auto-detects repository environments and tag patterns, validates all target tags against both local and remote
before creating any tag, and creates/pushes each tag sequentially.`,
	Example: `minhthetus-cli git tag-auto
minhthetus-cli git tag-auto -P -m "Hotfix release"
minhthetus-cli git tag-auto -rc`,
	Args: cobra.NoArgs,
	Annotations: map[string]string{
		"title": "Git Tag Auto",
	},
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{
			"-P", "--patch",
			"-N", "--minor",
			"-M", "--major",
			"-m", "--message",
			"-rc", "--reconfig",
			"-h", "--help",
		}, cobra.ShellCompDirectiveNoFileComp
	},
	Run: func(cmd *cobra.Command, args []string) {
		runTagDevStg()
	},
}

func init() {
	TagDevStgCmd.Flags().BoolVarP(&patchInc, "patch", "P", false, "Increment the patch version (e.g. 1.0.0 -> 1.0.1)")
	TagDevStgCmd.Flags().BoolVarP(&minorInc, "minor", "N", false, "Increment the minor version (e.g. 1.0.0 -> 1.1.0)")
	TagDevStgCmd.Flags().BoolVarP(&majorInc, "major", "M", false, "Increment the major version (e.g. 1.0.0 -> 2.0.0)")
	TagDevStgCmd.Flags().StringVarP(&message, "message", "m", "", "Provide a custom tag message")
	TagDevStgCmd.Flags().BoolVar(&reconfig, "reconfig", false, "Reconfigure the repository's tag environments (-rc)")

	TagDevStgCmd.MarkFlagsMutuallyExclusive("patch", "minor", "major")

	TagDevStgCmd.RegisterFlagCompletionFunc("message", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		templates := []string{
			"Release v",
			"dev release: ",
			"staging release: ",
			"hotfix release: ",
			"production release: ",
		}
		return templates, cobra.ShellCompDirectiveNoFileComp
	})
}

func runTagDevStg() {
	gitClient := internalgit.DefaultClient()

	// 1. Pre-flight repository & HEAD checks
	if !gitClient.IsRepo() {
		fmt.Println(ui.ErrorMessage("Current directory is not a Git repository."))
		os.Exit(1)
	}
	if !gitClient.HasCommits() {
		fmt.Println(ui.ErrorMessage("Repository has no commits yet (unborn HEAD). Create an initial commit first."))
		os.Exit(1)
	}
	currentBranch, err := gitClient.CurrentBranch()
	if err != nil {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to determine current branch: %v", err)))
		os.Exit(1)
	}

	fmt.Println(ui.InfoMessage("Starting tag workflow"))

	// 2. Check origin remote & fetch latest tags
	hasOrigin := gitClient.HasRemote("origin")
	if hasOrigin {
		fetchErr := ui.RunWithSpinner("Fetching latest tags from origin...", func() error {
			return gitClient.FetchTags()
		})
		if fetchErr != nil {
			fmt.Println(ui.WarningMessage(fmt.Sprintf("Could not fetch tags from origin: %v", fetchErr)))
		}
	} else {
		fmt.Println(ui.WarningMessage("No 'origin' remote configured. Running in local-only mode."))
	}

	// 3. Read all local tags
	localTags, err := gitClient.ListTags("")
	if err != nil {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to list local tags: %v", err)))
		os.Exit(1)
	}

	// 4. Resolve or configure repository tag environments
	rawCfg, err := gitClient.GetLocalConfig(LocalConfigTagConfigKey)
	if err != nil {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to read local git config (%s): %v", LocalConfigTagConfigKey, err)))
		os.Exit(1)
	}
	rawSandbox, _ := gitClient.GetLocalConfig(LocalConfigSandboxKey)
	rawProd, _ := gitClient.GetLocalConfig(LocalConfigProdKey)

	repoCfg, hasCfg, cfgLoadErr := LoadOrMigrateRepoTagConfig(rawCfg, rawSandbox, rawProd)
	if !reconfig && cfgLoadErr != nil {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Invalid tag configuration in local git config: %v. Run with -rc/--reconfig to update it.", cfgLoadErr)))
		os.Exit(1)
	}

	if reconfig || !hasCfg {
		configured, ok, cfgErr := configureRepoTagConfig(gitClient, localTags)
		if cfgErr != nil {
			if errors.Is(cfgErr, ui.ErrNonInteractiveTTY) {
				fmt.Println(ui.ErrorMessage(fmt.Sprintf("Cannot configure tag environments interactively without a terminal (TTY). Configure `%s` in .git/config or run in an interactive terminal.", LocalConfigTagConfigKey)))
			} else {
				fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to configure tag environments: %v", cfgErr)))
			}
			os.Exit(1)
		}
		if !ok {
			return
		}
		repoCfg = configured
	}

	// 5. Select target environment or group via UI
	targetLabel, activePatterns, ok, selErr := selectTargetPatterns(repoCfg)
	if selErr != nil {
		if errors.Is(selErr, ui.ErrNonInteractiveTTY) {
			fmt.Println(ui.ErrorMessage("Cannot select target environment interactively without a terminal (TTY)."))
		} else {
			fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to select target environment: %v", selErr)))
		}
		os.Exit(1)
	}
	if !ok {
		return
	}

	// 6. Compute base version across all patterns in the selected target
	details, baseVer := ComputeBaseVersionForPatterns(localTags, activePatterns)

	fmt.Println("")
	fmt.Printf("%s %s %s [%s] %s\n",
		ui.BlueStyle().Render(strings.TrimSpace(ui.InfoIcon)),
		ui.BoldStyle.Render("Target:"),
		ui.CyanStyle().Bold(true).Render(targetLabel),
		ui.CyanStyle().Render(strings.Join(activePatterns, ", ")),
		ui.GrayStyle().Render("(use -rc/--reconfig to change)"),
	)
	for _, d := range details {
		paddedPattern := ui.CyanStyle().Render(fmt.Sprintf("%-18s", d.Prefix+":"))
		if d.Found {
			fmt.Printf("%s Latest %s %s (%s)\n",
				ui.TagIcon,
				paddedPattern,
				ui.YellowStyle().Render(d.LatestTag),
				ui.GrayStyle().Render(d.Version.String()),
			)
		} else {
			fmt.Printf("%s Latest %s %s\n",
				ui.TagIcon,
				paddedPattern,
				ui.GrayStyle().Render("None"),
			)
		}
	}
	fmt.Printf("%s %s %s\n",
		ui.BlueStyle().Render(strings.TrimSpace(ui.InfoIcon)),
		ui.BoldStyle.Render("Base version:"),
		ui.GreenStyle().Bold(true).Render(baseVer.String()),
	)

	// 7. Determine target version (flags or interactive bump + custom semver)
	newVer, incType, ok, verErr := resolveTargetVersion(baseVer)
	if verErr != nil {
		if errors.Is(verErr, ui.ErrNonInteractiveTTY) {
			fmt.Println(ui.ErrorMessage("Cannot prompt for version bump without a terminal (TTY). Pass -P/--patch, -N/--minor, or -M/--major."))
		} else {
			fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to determine target version: %v", verErr)))
		}
		os.Exit(1)
	}
	if !ok {
		return
	}

	fmt.Println("")
	fmt.Printf("%s Incrementing version (%s)...\n", ui.HammerIcon, ui.BoldStyle.Render(incType))
	fmt.Printf("%s Target version: %s\n", ui.RocketIcon, ui.PurpleStyle().Bold(true).Render(newVer.String()))

	// 8. Resolve tag message
	tagMessage := strings.TrimSpace(message)
	isCustomMsg := tagMessage != ""
	if !isCustomMsg {
		entered, inputErr := ui.Input(fmt.Sprintf("Enter tag message (default: Release v%s)", newVer.String()), "")
		if errors.Is(inputErr, ui.ErrInputCanceled) {
			fmt.Println(ui.WarningMessage("Tagging cancelled."))
			return
		}
		if inputErr != nil {
			if errors.Is(inputErr, ui.ErrNonInteractiveTTY) {
				fmt.Println(ui.ErrorMessage("Cannot prompt for tag message without a terminal (TTY). Pass -m/--message \"<msg>\"."))
			} else {
				fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to read tag message: %v", inputErr)))
			}
			os.Exit(1)
		}
		entered = strings.TrimSpace(entered)
		if entered != "" {
			tagMessage = entered
			isCustomMsg = true
		} else {
			tagMessage = "Release v" + newVer.String()
		}
	}

	// 9. Atomic pre-flight check across ALL target tags on BOTH local and remote
	targetTags := BuildTargetTags(activePatterns, newVer)

	var remoteTags map[string]bool
	if hasOrigin {
		remoteErr := ui.RunWithSpinner("Checking remote tags on origin...", func() error {
			var listErr error
			remoteTags, listErr = gitClient.ListRemoteTags()
			return listErr
		})
		if remoteErr != nil {
			fmt.Println(ui.ErrorMessage(fmt.Sprintf("Pre-flight failed while querying origin remote: %v", remoteErr)))
			os.Exit(1)
		}
	}

	statuses := CheckTagAvailability(targetTags, gitClient.TagExistsLocally, remoteTags)
	if !HasAnyConflict(statuses) {
		fmt.Println(ui.SuccessMessage(fmt.Sprintf("Pre-flight check passed: %s", strings.Join(targetTags, ", "))))
	} else {
		fmt.Println("")
		fmt.Println(ui.ErrorMessage("Pre-flight check blocked! One or more target tags already exist:"))
		for _, s := range statuses {
			if s.HasConflict() {
				fmt.Printf("  %s %s — %s\n",
					ui.BulletIcon,
					ui.RedStyle().Bold(true).Render(s.Tag),
					ui.RedStyle().Render("exists on "+s.StatusLabel()),
				)
			} else {
				fmt.Printf("  %s %s — %s\n",
					ui.BulletIcon,
					ui.GreenStyle().Render(s.Tag),
					ui.GreenStyle().Render("available"),
				)
			}
		}

		missing := MissingTagsOnly(statuses)
		nextVer, nextTags, nextErr := NextAvailablePatchVersion(activePatterns, newVer, gitClient.TagExistsLocally, remoteTags)

		recoveryOpts := make([]string, 0, 3)
		if nextErr == nil {
			recoveryOpts = append(recoveryOpts, fmt.Sprintf("Auto-increment patch (+1) -> %s (%s)", nextVer.String(), strings.Join(nextTags, ", ")))
		}
		if len(missing) > 0 {
			recoveryOpts = append(recoveryOpts, fmt.Sprintf("Create & push missing tags only (%s)", strings.Join(missing, ", ")))
		}
		recoveryOpts = append(recoveryOpts, "Cancel")

		fmt.Println("")
		recoveryChoice, chooseErr := ui.ChooseWithDefault("Resolve tag conflict:", recoveryOpts, 0)
		if chooseErr != nil {
			if errors.Is(chooseErr, ui.ErrNonInteractiveTTY) {
				fmt.Println(ui.ErrorMessage("Pre-flight tag conflict cannot be resolved interactively without a terminal (TTY). Resolve the conflicting tags or run in an interactive terminal."))
			} else {
				fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to resolve tag conflict: %v", chooseErr)))
			}
			os.Exit(1)
		}
		if recoveryChoice == "" || recoveryChoice == "Cancel" {
			fmt.Println(ui.WarningMessage("Tagging cancelled. No tags were created."))
			return
		}

		if strings.HasPrefix(recoveryChoice, "Auto-increment") {
			newVer = nextVer
			targetTags = nextTags
			if !isCustomMsg {
				tagMessage = "Release v" + newVer.String()
			}
		} else if strings.HasPrefix(recoveryChoice, "Create & push missing") {
			targetTags = missing
		}
	}

	// 10. Sequential independent tag & push loop
	branchDisplay := currentBranch
	if currentBranch == "HEAD" {
		branchDisplay = "HEAD (detached)"
	}
	fmt.Printf("\n%s %s %s\n",
		ui.BlueStyle().Render(strings.TrimSpace(ui.InfoIcon)),
		ui.BoldStyle.Render("Current branch:"),
		ui.YellowStyle().Render(branchDisplay),
	)

	succeeded := make([]string, 0, len(targetTags))
	for i, tag := range targetTags {
		if err := gitClient.CreateAnnotatedTag(tag, "HEAD", tagMessage); err != nil {
			printPartialFailure(succeeded, tag, false, err, targetTags[i+1:])
			os.Exit(1)
		}

		if hasOrigin {
			pushErr := ui.RunWithSpinner(fmt.Sprintf("Pushing tag %s to origin...", tag), func() error {
				return gitClient.PushTag(tag)
			})
			if pushErr != nil {
				printPartialFailure(succeeded, tag, true, pushErr, targetTags[i+1:])
				os.Exit(1)
			}
			succeeded = append(succeeded, tag)
			fmt.Printf("%s %s %s\n",
				ui.GreenStyle().Render(ui.CheckIcon),
				ui.GreenStyle().Render("Created & Pushed:"),
				ui.BoldStyle.Render(tag),
			)
		} else {
			succeeded = append(succeeded, tag)
			fmt.Printf("%s %s %s\n",
				ui.GreenStyle().Render(ui.CheckIcon),
				ui.GreenStyle().Render("Created locally:"),
				ui.BoldStyle.Render(tag),
			)
		}
	}

	// 11. Final summary
	fmt.Println("")
	if hasOrigin {
		fmt.Println(ui.SuccessMessage(fmt.Sprintf("Successfully created and pushed %d tag(s) for version %s!", len(succeeded), newVer.String())))
	} else {
		fmt.Println(ui.SuccessMessage(fmt.Sprintf("Successfully created %d local tag(s) for version %s!", len(succeeded), newVer.String())))
	}
	for _, tag := range succeeded {
		fmt.Printf("  %s %s\n", ui.BlueStyle().Render(ui.TagIcon), ui.YellowStyle().Render(tag))
	}
}

func configureRepoTagConfig(gitClient internalgit.Client, localTags []string) (RepoTagConfig, bool, error) {
	detected := DetectTagEnvironments(localTags)
	envNames := SortedEnvNames(detected)

	fmt.Println("")
	fmt.Printf("%s %s\n",
		ui.SearchIcon,
		ui.BoldStyle.Render(fmt.Sprintf("Detected %d environment(s) from repository tags:", len(envNames))),
	)
	for _, env := range envNames {
		fmt.Printf("  %s %s: %s\n",
			ui.BulletIcon,
			ui.CyanStyle().Bold(true).Render(env),
			ui.YellowStyle().Render(strings.Join(detected.Environments[env], ", ")),
		)
	}

	fmt.Println("")
	confirmChoice, err := ui.ChooseWithDefault("Is this environment configuration correct?", []string{"Yes", "Not correct", "Quit"}, 0)
	if err != nil {
		return RepoTagConfig{}, false, err
	}
	if confirmChoice == "" || confirmChoice == "Quit" {
		fmt.Println(ui.WarningMessage("Configuration cancelled."))
		return RepoTagConfig{}, false, nil
	}

	cfg := detected
	if confirmChoice == "Not correct" {
		editedCfg, ok, tsErr := editConfigViaTSFile(gitClient, detected)
		if tsErr != nil {
			return RepoTagConfig{}, false, tsErr
		}
		if !ok {
			return RepoTagConfig{}, false, nil
		}
		cfg = editedCfg
	}

	if len(NonProdEnvNames(cfg)) >= 2 && len(cfg.Groups) == 0 {
		groupedCfg, ok, grpErr := promptNonProdGroups(cfg)
		if grpErr != nil {
			return RepoTagConfig{}, false, grpErr
		}
		if !ok {
			return RepoTagConfig{}, false, nil
		}
		cfg = groupedCfg
	}

	encoded, err := MarshalRepoTagConfig(cfg)
	if err != nil {
		return RepoTagConfig{}, false, err
	}
	if err := gitClient.SetLocalConfig(LocalConfigTagConfigKey, encoded); err != nil {
		return RepoTagConfig{}, false, err
	}

	fmt.Println(ui.SuccessMessage(fmt.Sprintf("Saved tag configuration to .git/config (%s)", LocalConfigTagConfigKey)))
	return cfg, true, nil
}

func editConfigViaTSFile(gitClient internalgit.Client, guessed RepoTagConfig) (RepoTagConfig, bool, error) {
	gitDir, err := gitClient.Run("rev-parse", "--git-dir")
	if err != nil || strings.TrimSpace(gitDir) == "" {
		gitDir = ".git"
	}
	absGitDir, absErr := filepath.Abs(strings.TrimSpace(gitDir))
	if absErr == nil {
		gitDir = absGitDir
	}
	tsPath := filepath.Join(gitDir, TSConfigFileName)

	if writeErr := os.WriteFile(tsPath, []byte(RenderTSConfig(guessed)), 0644); writeErr != nil {
		return RepoTagConfig{}, false, fmt.Errorf("failed to create %s: %w", tsPath, writeErr)
	}
	defer os.Remove(tsPath)

	fmt.Println("")
	fmt.Println(ui.InfoMessage("Created temporary config file for editing:"))
	fmt.Printf("  %s\n", ui.CyanStyle().Underline(true).Render(tsPath))
	fmt.Println(ui.GrayStyle().Render("  Edit and save the .ts file in your editor, then select \"Updated\" below."))

	for {
		fmt.Println("")
		choice, chooseErr := ui.ChooseWithDefault("Confirm after updating the .ts file:", []string{"Updated", "Quit"}, 0)
		if chooseErr != nil {
			return RepoTagConfig{}, false, chooseErr
		}
		if choice == "" || choice == "Quit" {
			fmt.Println(ui.WarningMessage("Configuration cancelled."))
			return RepoTagConfig{}, false, nil
		}

		raw, readErr := os.ReadFile(tsPath)
		if readErr != nil {
			fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to read %s: %v", tsPath, readErr)))
			continue
		}
		parsed, parseErr := ParseTSConfig(string(raw))
		if parseErr != nil {
			fmt.Println(ui.ErrorMessage(fmt.Sprintf("Config error: %v. Fix the .ts file and select \"Updated\" again.", parseErr)))
			continue
		}
		return parsed, true, nil
	}
}

func promptNonProdGroups(cfg RepoTagConfig) (RepoTagConfig, bool, error) {
	nonProd := NonProdEnvNames(cfg)
	fmt.Println("")
	fmt.Println(ui.InfoMessage(fmt.Sprintf("Detected %d non-prod environments (%s).", len(nonProd), strings.Join(nonProd, ", "))))
	choice, err := ui.ChooseWithDefault("Group non-prod environments to tag together in one run?", []string{
		"Yes, create a group",
		"No, keep all separate",
	}, 0)
	if err != nil {
		return cfg, false, err
	}
	if choice == "" {
		fmt.Println(ui.WarningMessage("Configuration cancelled."))
		return cfg, false, nil
	}
	if strings.HasPrefix(choice, "No") {
		return cfg, true, nil
	}

	if cfg.Groups == nil {
		cfg.Groups = make(map[string][]string)
	}

	for {
		fmt.Println("")
		selectedFlags, multiErr := ui.MultiChoose("Select environments to group together:", nonProd, make([]bool, len(nonProd)), 0)
		if multiErr != nil {
			if errors.Is(multiErr, ui.ErrSelectionCanceled) {
				fmt.Println(ui.WarningMessage("Group creation skipped."))
				return cfg, true, nil
			}
			return cfg, false, multiErr
		}

		members := make([]string, 0, len(nonProd))
		for i, checked := range selectedFlags {
			if checked {
				members = append(members, nonProd[i])
			}
		}
		if len(members) < 2 {
			fmt.Println(ui.WarningMessage("Select at least 2 environments to form a group (or skip)."))
		} else {
			defaultName := strings.Join(members, " + ")
			enteredName, inputErr := ui.Input(fmt.Sprintf("Group name (default: %s)", defaultName), "")
			if errors.Is(inputErr, ui.ErrInputCanceled) {
				fmt.Println(ui.WarningMessage("Group creation skipped."))
				return cfg, true, nil
			}
			if inputErr != nil {
				return cfg, false, inputErr
			}
			groupName := strings.TrimSpace(enteredName)
			if groupName == "" {
				groupName = defaultName
			}
			cfg.Groups[groupName] = members
			fmt.Println(ui.SuccessMessage(fmt.Sprintf("Added group %q -> [%s]", groupName, strings.Join(members, ", "))))
		}

		moreChoice, moreErr := ui.ChooseWithDefault("Add another group?", []string{"Done", "Add another group"}, 0)
		if moreErr != nil {
			return cfg, false, moreErr
		}
		if moreChoice == "" || moreChoice == "Done" {
			break
		}
	}

	return cfg, true, nil
}

func selectTargetPatterns(cfg RepoTagConfig) (string, []string, bool, error) {
	opts := BuildTargetOptions(cfg)
	if len(opts) == 0 {
		return "", nil, false, fmt.Errorf("no environments configured")
	}
	if len(opts) == 1 {
		return opts[0].Display, opts[0].Patterns, true, nil
	}

	labels := make([]string, 0, len(opts))
	for _, o := range opts {
		labels = append(labels, o.Label)
	}

	fmt.Println("")
	chosen, err := ui.ChooseWithDefault("Select target environment / group:", labels, 0)
	if err != nil {
		return "", nil, false, err
	}
	if chosen == "" {
		fmt.Println(ui.WarningMessage("Tagging cancelled."))
		return "", nil, false, nil
	}

	for _, o := range opts {
		if o.Label == chosen {
			return o.Display, o.Patterns, true, nil
		}
	}
	return "", nil, false, fmt.Errorf("unexpected target selection %q", chosen)
}

func resolveTargetVersion(baseVer SemVer) (SemVer, string, bool, error) {
	if patchInc {
		v, _ := baseVer.Bump("patch")
		return v, "patch", true, nil
	}
	if minorInc {
		v, _ := baseVer.Bump("minor")
		return v, "minor", true, nil
	}
	if majorInc {
		v, _ := baseVer.Bump("major")
		return v, "major", true, nil
	}

	majorVer, _ := baseVer.Bump("major")
	minorVer, _ := baseVer.Bump("minor")
	patchVer, _ := baseVer.Bump("patch")

	options := []string{
		fmt.Sprintf("major (%s)", majorVer.String()),
		fmt.Sprintf("minor (%s)", minorVer.String()),
		fmt.Sprintf("patch (%s)", patchVer.String()),
		"custom (enter version manually)",
	}

	fmt.Println("")
	choice, err := ui.ChooseWithDefault("Select version bump type:", options, 2)
	if err != nil {
		return SemVer{}, "", false, err
	}
	if choice == "" {
		fmt.Println(ui.WarningMessage("Version selection cancelled."))
		return SemVer{}, "", false, nil
	}

	switch {
	case strings.HasPrefix(choice, "major"):
		return majorVer, "major", true, nil
	case strings.HasPrefix(choice, "minor"):
		return minorVer, "minor", true, nil
	case strings.HasPrefix(choice, "patch"):
		return patchVer, "patch", true, nil
	default:
		for {
			raw, inputErr := ui.Input("Enter custom semantic version (e.g. 1.2.3 or v1.2.3)", "")
			if errors.Is(inputErr, ui.ErrInputCanceled) {
				fmt.Println(ui.WarningMessage("Custom version input cancelled."))
				return SemVer{}, "", false, nil
			}
			if inputErr != nil {
				return SemVer{}, "", false, inputErr
			}
			parsed, parseErr := ParseUserSemVer(raw)
			if parseErr != nil {
				fmt.Println(ui.ErrorMessage(parseErr.Error()))
				continue
			}
			return parsed, "custom", true, nil
		}
	}
}

func printPartialFailure(succeeded []string, failedTag string, createdLocally bool, err error, remaining []string) {
	fmt.Println("")
	if createdLocally {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to push tag %s to origin: %v", failedTag, err)))
	} else {
		fmt.Println(ui.ErrorMessage(fmt.Sprintf("Failed to create tag %s: %v", failedTag, err)))
	}

	if len(succeeded) > 0 {
		fmt.Printf("  %s %s %s\n", ui.GreenStyle().Render(ui.CheckIcon), ui.BoldStyle.Render("Succeeded:"), strings.Join(succeeded, ", "))
	}
	if createdLocally {
		fmt.Printf("  %s %s %s (hint: retry with `git push origin refs/tags/%s` or delete with `git tag -d %s`)\n",
			ui.YellowStyle().Render(ui.WarningIcon),
			ui.BoldStyle.Render("Created locally only:"),
			ui.YellowStyle().Render(failedTag),
			failedTag,
			failedTag,
		)
	}
	if len(remaining) > 0 {
		fmt.Printf("  %s %s %s\n", ui.GrayStyle().Render(ui.BulletIcon), ui.BoldStyle.Render("Not created:"), strings.Join(remaining, ", "))
	}
}
