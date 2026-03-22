package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	seedrapi "github.com/Aayush9029/seedr/internal/api"
	"github.com/Aayush9029/seedr/internal/config"
	"github.com/Aayush9029/seedr/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var version = "0.2.0"

func main() {
	rootCmd := &cobra.Command{
		Use:     "seedr",
		Short:   "Seedr.cc CLI — manage your cloud torrents",
		Version: version,
		RunE:    runTUI,
	}

	rootCmd.AddCommand(
		loginCmd(),
		lsCmd(),
		addCmd(),
		dlCmd(),
		rmCmd(),
		searchCmd(),
		statusCmd(),
		archiveCmd(),
		configCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// ensureAuth loads config and ensures we have a valid token.
func ensureAuth() (*config.Config, *seedrapi.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("loading config: %w", err)
	}

	client := seedrapi.NewClient(cfg)

	if !cfg.HasToken() {
		fmt.Println("No saved token. Please login.")
		if err := interactiveLogin(cfg, client); err != nil {
			return nil, nil, err
		}
	}

	return cfg, client, nil
}

func interactiveLogin(cfg *config.Config, client *seedrapi.Client) error {
	reader := bufio.NewReader(os.Stdin)

	email := cfg.Email
	fmt.Printf("Email [%s]: ", email)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line != "" {
		email = line
	}

	fmt.Print("Password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	if err := client.Login(email, password); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	fmt.Println("Login successful! Token saved.")
	return nil
}

func runTUI(cmd *cobra.Command, args []string) error {
	_, client, err := ensureAuth()
	if err != nil {
		return err
	}

	m := tui.NewModel(client)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}
	return nil
}

func loginCmd() *cobra.Command {
	var email, password string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Login with email and password",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			client := seedrapi.NewClient(cfg)

			if email == "" {
				email = cfg.Email
			}

			if password == "" {
				reader := bufio.NewReader(os.Stdin)
				fmt.Printf("Email [%s]: ", email)
				line, _ := reader.ReadString('\n')
				line = strings.TrimSpace(line)
				if line != "" {
					email = line
				}
				fmt.Print("Password: ")
				pw, _ := reader.ReadString('\n')
				password = strings.TrimSpace(pw)
			}

			if err := client.Login(email, password); err != nil {
				return err
			}

			fmt.Println("✓ Logged in. Token saved to", config.Path())
			return nil
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Email address")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password")
	return cmd
}

func lsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ls [folder_id]",
		Short: "List folder contents",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			folderID := "0"
			if len(args) > 0 {
				folderID = args[0]
			}

			contents, err := client.ListContents(folderID)
			if err != nil {
				return err
			}

			name := contents.Name
			if name == "" {
				name = "My Files"
			}
			fmt.Printf("  %s\n\n", name)

			empty := true

			for _, f := range contents.Folders {
				empty = false
				fmt.Printf("    %-60s  %10s  id:%d\n",
					f.Name,
					seedrapi.FormatSize(f.Size),
					f.ID)
			}
			for _, f := range contents.Files {
				empty = false
				icon := "  "
				if f.PlayVideo {
					icon = "  "
				} else if f.PlayAudio {
					icon = "  "
				}
				fmt.Printf("  %s %-58s  %10s  id:%d\n",
					icon,
					f.Name,
					seedrapi.FormatSize(f.Size),
					f.FolderFileID)
			}
			for _, t := range contents.Torrents {
				empty = false
				if t.Progress >= 100 {
					fmt.Printf("  ✓ %-58s  %10s  id:%d\n",
						t.Name,
						seedrapi.FormatSize(t.Size),
						t.ID)
				} else {
					bar := renderCLIProgress(t.Progress, 15)
					fmt.Printf("    %-58s  %s %3.0f%%  id:%d\n",
						t.Name,
						bar,
						t.Progress,
						t.ID)
				}
			}

			if empty {
				fmt.Println("  (empty)")
			}

			pct := float64(0)
			if contents.SpaceMax > 0 {
				pct = float64(contents.SpaceUsed) / float64(contents.SpaceMax) * 100
			}
			fmt.Printf("\n  Storage: %s / %s (%.0f%%)\n",
				seedrapi.FormatSize(contents.SpaceUsed),
				seedrapi.FormatSize(contents.SpaceMax),
				pct)

			return nil
		},
	}
}

func addCmd() *cobra.Command {
	var folderID string
	var watch bool

	cmd := &cobra.Command{
		Use:   "add <magnet_or_url>",
		Short: "Add a torrent by magnet link or URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			input := args[0]
			resp, err := client.AddTorrent(input, folderID)
			if err != nil {
				return fmt.Errorf("failed to add torrent: %w", err)
			}
			if resp.Error != "" {
				return fmt.Errorf("%s", resp.Error)
			}

			title := resp.Title
			if title == "" {
				title = magnetDisplayName(input)
			}

			fmt.Printf("✓ Added: %s\n", title)

			if !watch {
				if resp.ProgressURL != "" {
					fmt.Println("  Use -w to watch download progress")
				}
				return nil
			}

			if resp.ProgressURL == "" {
				fmt.Println("  No progress URL available")
				return nil
			}

			// Poll progress until complete
			fmt.Println()
			failures := 0
			for {
				prog, err := client.GetTorrentProgress(resp.ProgressURL)
				if err != nil {
					failures++
					if failures > 5 {
						return fmt.Errorf("lost connection to progress tracker")
					}
					time.Sleep(2 * time.Second)
					continue
				}
				failures = 0

				// Use title from progress if we didn't have one
				if prog.Title != "" && title == magnetDisplayName(input) {
					title = prog.Title
					fmt.Printf("\r  %s\n", title)
				}

				bar := renderCLIProgress(float64(prog.Progress), 30)
				rate := seedrapi.FormatSize(prog.Rate) + "/s"
				fmt.Printf("\r  %s %3d%%  ↓ %-12s S:%d",
					bar, prog.Progress, rate, prog.Seeders)

				if prog.Progress >= 100 {
					fmt.Printf("\n\n✓ Download complete!\n")
					break
				}
				if prog.Stopped {
					fmt.Printf("\n\n⚠ Torrent stopped")
					if len(prog.Warnings) > 0 {
						fmt.Printf(": %s", strings.Join(prog.Warnings, ", "))
					}
					fmt.Println()
					break
				}

				time.Sleep(2 * time.Second)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&folderID, "folder", "f", "-1", "Target folder ID")
	cmd.Flags().BoolVarP(&watch, "watch", "w", false, "Watch download progress")
	return cmd
}

func dlCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "dl <folder_file_id>",
		Short: "Get download URL for a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			resp, err := client.FetchFile(args[0])
			if err != nil {
				return err
			}
			if resp.Error != "" {
				return fmt.Errorf("fetch failed: %s", resp.Error)
			}

			if resp.Name != "" {
				fmt.Printf("  %s (%s)\n", resp.Name, seedrapi.FormatSize(resp.Size))
			}
			fmt.Println(resp.URL)
			return nil
		},
	}
}

func rmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <type> <id>",
		Short: "Delete a file, folder, or torrent (type: file|folder|torrent)",
		Long: `Delete an item from your Seedr account.

Examples:
  seedr rm folder 123
  seedr rm file 456
  seedr rm torrent 789`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			itemType := args[0]
			itemID := args[1]

			switch itemType {
			case "file", "f":
				err = client.DeleteFile(itemID)
			case "folder", "dir", "d":
				err = client.DeleteFolder(itemID)
			case "torrent", "t":
				err = client.DeleteTorrent(itemID)
			default:
				return fmt.Errorf("unknown type %q — use file, folder, or torrent", itemType)
			}

			if err != nil {
				return err
			}

			fmt.Printf("✓ Deleted %s %s\n", itemType, itemID)
			return nil
		},
	}
}

func searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search files",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			query := strings.Join(args, " ")
			resp, err := client.SearchFiles(query)
			if err != nil {
				return err
			}
			if resp.Error != "" {
				return fmt.Errorf("search failed: %s", resp.Error)
			}

			if len(resp.Folders) == 0 && len(resp.Files) == 0 {
				fmt.Printf("  No results for %q\n", query)
				return nil
			}

			fmt.Printf("  Results for %q:\n\n", query)

			for _, f := range resp.Folders {
				fmt.Printf("    %-50s  %10s  id:%d\n",
					f.Name, seedrapi.FormatSize(f.Size), f.ID)
			}
			for _, f := range resp.Files {
				fmt.Printf("    %-50s  %10s  id:%d\n",
					f.Name, seedrapi.FormatSize(f.Size), f.FolderFileID)
			}
			return nil
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show account info and storage usage",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			settings, err := client.GetSettings()
			if err != nil {
				return fmt.Errorf("getting settings: %w", err)
			}

			mb, err := client.GetMemoryBandwidth()
			if err != nil {
				return fmt.Errorf("getting storage info: %w", err)
			}

			plan := "Free"
			if mb.IsPremium != 0 {
				plan = "Premium"
			}
			if settings.Account.PackageName != "" {
				plan = settings.Account.PackageName
			}

			pct := float64(0)
			if mb.SpaceMax > 0 {
				pct = float64(mb.SpaceUsed) / float64(mb.SpaceMax) * 100
			}
			bar := renderCLIProgress(pct, 20)

			fmt.Printf("  Account:   %s (%s)\n", settings.Account.Username, settings.Account.Email)
			fmt.Printf("  Plan:      %s\n", plan)
			fmt.Printf("  Storage:   %s %s / %s (%.0f%%)\n",
				bar,
				seedrapi.FormatSize(mb.SpaceUsed),
				seedrapi.FormatSize(mb.SpaceMax),
				pct)
			fmt.Printf("  Bandwidth: %s / %s\n",
				seedrapi.FormatSize(mb.BandwidthUsed),
				seedrapi.FormatSize(mb.BandwidthMax))

			return nil
		},
	}
}

func archiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "archive <folder_id>",
		Short: "Create a zip archive of a folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			resp, err := client.CreateArchive(args[0])
			if err != nil {
				return err
			}
			if resp.Error != "" {
				return fmt.Errorf("archive failed: %s", resp.Error)
			}

			fmt.Println("✓ Archive created")
			if resp.URL != "" {
				fmt.Println(resp.URL)
			}
			return nil
		},
	}
}

func configCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show config file location and auth state",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.Load()
			if err != nil {
				fmt.Printf("  Error: %v\n", err)
				return
			}

			fmt.Printf("  Config: %s\n", config.Path())
			fmt.Printf("  Email:  %s\n", cfg.Email)
			if cfg.HasToken() {
				fmt.Println("  Auth:   ✓ logged in")
			} else {
				fmt.Println("  Auth:   ✗ not logged in")
			}
		},
	}
}

// magnetDisplayName extracts a human-readable name from a magnet URI.
func magnetDisplayName(magnet string) string {
	u, err := url.Parse(magnet)
	if err != nil {
		return "unknown torrent"
	}

	if dn := u.Query().Get("dn"); dn != "" {
		return strings.ReplaceAll(dn, "+", " ")
	}

	xt := u.Query().Get("xt")
	if strings.HasPrefix(xt, "urn:btih:") {
		hash := strings.TrimPrefix(xt, "urn:btih:")
		if len(hash) > 16 {
			return hash[:16] + "…"
		}
		return hash
	}

	return "unknown torrent"
}

func renderCLIProgress(pct float64, width int) string {
	filled := int(pct / 100 * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", empty) + "]"
}
