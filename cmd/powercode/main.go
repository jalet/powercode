package main

import (
	"bufio"
	"embed"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jalet/powercode/internal/config"
	"github.com/jalet/powercode/internal/docker"
	"github.com/jalet/powercode/internal/flags"
	"github.com/jalet/powercode/internal/paths"
	"github.com/jalet/powercode/internal/prompt"
	"github.com/jalet/powercode/internal/provider"
	"github.com/jalet/powercode/internal/secret"
	"github.com/jalet/powercode/internal/stats"
	"github.com/jalet/powercode/internal/version"
)

//go:embed build_context
var containerFS embed.FS

// run flags
var (
	flagName        string
	flagFolders     []string
	flagImage       string
	flagProvider    string
	flagAPIKey      string
	flagProviderArgs []string

	flagFirewall    *bool
	flagFirewallVal = &flags.BoolPtrValue{Val: &flagFirewall}

	flagRTK    *bool
	flagRTKVal = &flags.BoolPtrValue{Val: &flagRTK}
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "powercode",
		Short: "Run AI coding agents in isolated Docker containers",
		Long: `powercode launches AI coding agents (Claude Code, Codex, Gemini, Aider) inside
isolated Docker containers. Only the folders you choose are mounted; host
secrets, env vars, and config files are never exposed.

Configuration is loaded in this order (later overrides earlier):
  1. Global config: $XDG_CONFIG_HOME/powercode/config.toml
  2. Local config:  ./powercode.toml
  3. Command-line flags

Run 'powercode init' in a project directory to create a local config file.`,
		Version: version.Version,
		Args:    cobra.ArbitraryArgs,
		RunE:    runCmdFn,
	}

	addRunFlags(root)

	root.AddCommand(
		runCmd(),
		buildCmd(),
		initCmd(),
		updateCmd(),
		psCmd(),
		stopCmd(),
		shellCmd(),
		statsCmd(),
		completionCmd(),
	)

	return root
}

func addRunFlags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&flagName, "name", "n", "", "Project name (defaults to config or prompts)")
	cmd.Flags().StringArrayVarP(&flagFolders, "folder", "f", nil, "Folder to mount (repeatable)")
	cmd.Flags().StringVarP(&flagImage, "image", "i", "", "Docker image to use")
	cmd.Flags().StringVarP(&flagProvider, "provider", "p", "", "AI provider: claude, codex, gemini, aider")
	cmd.Flags().StringVar(&flagAPIKey, "api-key", "", "API key (overrides env var)")
	cmd.Flags().Var(flagFirewallVal, "firewall", "Enable/disable network firewall (true/false)")
	cmd.Flags().Var(flagRTKVal, "rtk", "Enable/disable RTK hooks (true/false)")
	cmd.Flags().StringArrayVarP(&flagProviderArgs, "provider-arg", "a", nil, "Extra args for the provider command (repeatable)")
}

func runCmdFn(_ *cobra.Command, args []string) error {
	return runProject(args)
}

func runProject(trailingArgs []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Apply flag overrides
	if flagName != "" {
		cfg.Name = flagName
	}
	if len(flagFolders) > 0 {
		cfg.Folders = flagFolders
	}
	if flagImage != "" {
		cfg.Image = flagImage
	}
	if flagProvider != "" {
		cfg.Provider = flagProvider
	}
	if flagFirewall != nil {
		cfg.Firewall.Enabled = flagFirewall
	}
	if flagRTK != nil {
		cfg.RTK.Enabled = flagRTK
	}
	if len(flagProviderArgs) > 0 {
		cfg.ProviderArgs = append(cfg.ProviderArgs, flagProviderArgs...)
	}
	if len(trailingArgs) > 0 {
		cfg.ProviderArgs = append(cfg.ProviderArgs, trailingArgs...)
	}

	config.ApplyDefaults(cfg)

	prov, err := provider.Lookup(cfg.Provider)
	if err != nil {
		return err
	}

	apiKey := secret.ResolveAPIKey(cfg.APIKeyEnv, flagAPIKey)

	// Interactive prompts if needed
	if cfg.Name == "" || len(cfg.Folders) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		if cfg.Name == "" {
			cfg.Name = prompt.String(scanner, "Project name")
			if cfg.Name == "" {
				return fmt.Errorf("project name is required")
			}
		}
		if len(cfg.Folders) == 0 {
			folders, err := prompt.Folders(scanner)
			if err != nil {
				return err
			}
			cfg.Folders = folders
		}
	}

	if err := docker.EnsureImage(cfg.Image, prov, containerFS); err != nil {
		return fmt.Errorf("ensuring image: %w", err)
	}

	resolved, err := paths.ResolveFolders(cfg.Folders)
	if err != nil {
		return fmt.Errorf("resolving folders: %w", err)
	}
	mounts := paths.BuildMounts(resolved)

	dataDir := paths.PersistentDataDir(cfg.Name)
	histDir := paths.HistoryDir(cfg.Name)
	npmDir := paths.NpmGlobalDir(cfg.Name)
	homeDir := paths.HomeDir(cfg.Name)

	for _, dir := range []string{dataDir, histDir, npmDir, homeDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating persistent dir %s: %w", dir, err)
		}
	}

	containerName := fmt.Sprintf("%s-%s", docker.ContainerPrefix, cfg.Name)
	docker.PrintSummary(cfg, prov, mounts, containerName, apiKey)

	runArgs, cleanup, err := docker.BuildRunArgs(cfg, prov, apiKey, mounts, dataDir, histDir, npmDir, homeDir)
	if err != nil {
		return err
	}
	defer cleanup()

	return docker.Run(runArgs)
}

func runCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Launch an AI coding agent container",
		Long:  "Launch the configured AI coding agent in an isolated Docker container.",
		Example: `  # Use config from powercode.toml
  powercode run

  # Override provider and mount specific folder
  powercode run -p codex -f ./myproject

  # Quick launch with all flags
  powercode run -n myapp -f . -p claude`,
		Args: cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			return runProject(args)
		},
	}
	addRunFlags(cmd)
	return cmd
}

func buildCmd() *cobra.Command {
	var noCache bool
	var buildProvider string

	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build the provider Docker image",
		Long:  "Build the powercode Docker image for the configured or specified provider.",
		Example: `  powercode build
  powercode build --no-cache
  powercode build --provider aider`,
		RunE: func(_ *cobra.Command, _ []string) error {
			if buildProvider == "" {
				cfg, _ := config.Load()
				config.ApplyDefaults(cfg)
				buildProvider = cfg.Provider
			}
			prov, err := provider.Lookup(buildProvider)
			if err != nil {
				return err
			}
			image := fmt.Sprintf("powercode:%s", prov.Name)
			if prov.Name == "claude" {
				image = "powercode:latest"
			}
			return docker.Build(noCache, image, prov, containerFS)
		},
	}
	cmd.Flags().BoolVar(&noCache, "no-cache", false, "Disable Docker build cache")
	cmd.Flags().StringVarP(&buildProvider, "provider", "p", "", "Provider to build image for")
	return cmd
}

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a powercode.toml config file",
		Long:  "Initialize a powercode.toml configuration file in the current directory.",
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := config.GenerateConfigFile(); err != nil {
				return err
			}
			fmt.Println("Created powercode.toml")
			return nil
		},
	}
}

func updateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update [project-name]",
		Short: "Update the provider package in a project's persistent volume",
		Long:  "Run npm update or pip install --upgrade for the provider package.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := ""
			if len(args) > 0 {
				name = args[0]
			} else {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				name = cfg.Name
			}
			if name == "" {
				return fmt.Errorf("project name required: provide as argument or set in powercode.toml")
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			config.ApplyDefaults(cfg)
			cfg.Name = name

			prov, err := provider.Lookup(cfg.Provider)
			if err != nil {
				return err
			}

			npmDir := paths.NpmGlobalDir(name)
			if err := os.MkdirAll(npmDir, 0755); err != nil {
				return err
			}

			var updateCmd string
			if prov.Runtime == "node" {
				updateCmd = fmt.Sprintf("npm update -g %s", prov.Command)
			} else {
				updateCmd = fmt.Sprintf("pip install --upgrade %s", prov.Command)
			}

			runArgs := []string{
				"run", "--rm",
				"-v", fmt.Sprintf("%s:/usr/local/share/npm-global", npmDir),
				cfg.Image,
				"sh", "-c", updateCmd,
			}
			return docker.Run(runArgs)
		},
	}
}

func psCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ps",
		Short: "List running powercode containers",
		RunE: func(_ *cobra.Command, _ []string) error {
			output, err := docker.ListContainers()
			if err != nil {
				return err
			}
			fmt.Println(output)
			return nil
		},
	}
}

func stopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop <project-name>",
		Short: "Stop a running powercode container",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return docker.StopContainer(args[0])
		},
	}
}

func shellCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shell <project-name>",
		Short: "Open a shell in a running powercode container",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return docker.ShellInto(args[0])
		},
	}
}

func statsCmd() *cobra.Command {
	var flagDaily, flagWeekly, flagMonthly bool
	var flagSince int

	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show RTK token-saving statistics for the current project",
		Long:  "Fetch RTK token-saving statistics from the running container and display them in the terminal.",
		Example: `  powercode stats
  powercode stats --daily
  powercode stats --weekly
  powercode stats --monthly
  powercode stats --since 30`,
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			config.ApplyDefaults(cfg)
			if cfg.Name == "" {
				return fmt.Errorf("project name required: set in powercode.toml or run from a project directory")
			}

			raw, err := docker.RTKGain(cfg.Name)
			if err != nil {
				return err
			}

			s, err := stats.Parse(raw)
			if err != nil {
				return err
			}

			showAll := !flagDaily && !flagWeekly && !flagMonthly

			stats.PrintSummary(s)

			if showAll || flagDaily {
				since := flagSince
				if showAll {
					since = 7
				}
				stats.PrintDaily(s.Daily, since)
			}
			if flagWeekly {
				stats.PrintWeekly(s.Weekly)
			}
			if flagMonthly {
				stats.PrintMonthly(s.Monthly)
			}
			fmt.Println()
			return nil
		},
	}

	cmd.Flags().BoolVar(&flagDaily, "daily", false, "Show full daily breakdown")
	cmd.Flags().BoolVar(&flagWeekly, "weekly", false, "Show weekly breakdown")
	cmd.Flags().BoolVar(&flagMonthly, "monthly", false, "Show monthly breakdown")
	cmd.Flags().IntVar(&flagSince, "since", 7, "Show last N days (used with --daily or default view)")
	return cmd
}

func completionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:       "completion [bash|zsh|fish]",
		Short:     "Generate shell completion scripts",
		Long: `Generate shell completion scripts for powercode.

Bash:
  source <(powercode completion bash)

Zsh:
  echo 'source <(powercode completion zsh)' >> ~/.zshrc

Fish:
  powercode completion fish | source`,
		ValidArgs: []string{"bash", "zsh", "fish"},
		Args:      cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			default:
				return fmt.Errorf("unsupported shell: %s", args[0])
			}
		},
	}
	return cmd
}
