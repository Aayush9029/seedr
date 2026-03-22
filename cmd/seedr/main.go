package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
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
		proxyCmd(),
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

func proxyCmd() *cobra.Command {
	var folderID string
	var outDir string
	var clean bool

	cmd := &cobra.Command{
		Use:   "proxy <magnet_or_url>",
		Short: "Add torrent, wait for download, then download files locally",
		Long: `Proxy downloads through Seedr: adds the torrent, polls until the
server finishes downloading, then streams all files to your machine.

Examples:
  seedr proxy "magnet:?xt=urn:btih:ABC123"
  seedr proxy -o ~/Downloads "magnet:?xt=urn:btih:ABC123"
  seedr proxy --clean "magnet:?xt=urn:btih:ABC123"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			input := args[0]
			title := magnetDisplayName(input)

			// ── Phase 1: Add torrent ──
			fmt.Printf("\n  ⇡ Adding torrent...\n")

			resp, err := client.AddTorrent(input, folderID)
			if err != nil {
				return fmt.Errorf("failed to add torrent: %w", err)
			}
			if resp.Error != "" {
				return fmt.Errorf("%s", resp.Error)
			}

			if resp.Title != "" {
				title = resp.Title
			}
			fmt.Printf("  ✓ %s\n\n", title)

			// ── Phase 2: Wait for server-side download ──
			if resp.ProgressURL != "" {
				fmt.Printf("  ⇣ Seedr is downloading...\n\n")
				failures := 0
				start := time.Now()

				for {
					prog, err := client.GetTorrentProgress(resp.ProgressURL)
					if err != nil {
						failures++
						if failures > 10 {
							return fmt.Errorf("lost connection to progress tracker")
						}
						time.Sleep(2 * time.Second)
						continue
					}
					failures = 0

					if prog.Title != "" && title == magnetDisplayName(input) {
						title = prog.Title
					}

					elapsed := time.Since(start).Truncate(time.Second)
					bar := renderCLIProgress(float64(prog.Progress), 30)
					rate := seedrapi.FormatSize(prog.Rate) + "/s"
					fmt.Printf("\r    %s %3d%%  ↓ %-12s S:%-4d %s",
						bar, prog.Progress, rate, prog.Seeders, elapsed)

					if prog.Progress >= 100 {
						fmt.Printf("\n\n  ✓ Server download complete\n")
						break
					}
					if prog.Stopped {
						fmt.Println()
						if len(prog.Warnings) > 0 {
							return fmt.Errorf("torrent stopped: %s", strings.Join(prog.Warnings, ", "))
						}
						return fmt.Errorf("torrent stopped unexpectedly")
					}

					time.Sleep(2 * time.Second)
				}
			} else {
				// No progress URL — poll via folder listing
				fmt.Printf("  ⇣ Seedr is downloading (polling)...\n\n")
				start := time.Now()

				for {
					contents, err := client.ListContents("0")
					if err != nil {
						time.Sleep(3 * time.Second)
						continue
					}

					// Check for active torrents
					activeTorrent := false
					for _, t := range contents.Torrents {
						elapsed := time.Since(start).Truncate(time.Second)
						bar := renderCLIProgress(t.Progress, 30)
						rate := seedrapi.FormatSize(t.DownloadRate) + "/s"

						if t.Name != "" {
							title = t.Name
						}

						fmt.Printf("\r    %s %3.0f%%  ↓ %-12s S:%-4d %s",
							bar, t.Progress, rate, t.Seeders, elapsed)

						if t.Progress < 100 {
							activeTorrent = true
						}
						break // only care about the first/our torrent
					}

					if !activeTorrent && len(contents.Torrents) == 0 {
						// Check if a new folder appeared (download might be done)
						if len(contents.Folders) > 0 {
							fmt.Printf("\n\n  ✓ Server download complete\n")
							break
						}
					}

					if !activeTorrent && len(contents.Torrents) > 0 {
						fmt.Printf("\n\n  ✓ Server download complete\n")
						break
					}

					time.Sleep(3 * time.Second)
				}
			}

			// ── Phase 3: Find the downloaded folder ──
			fmt.Printf("  ⌕ Finding files...\n")

			// Retry a few times — folder may take a moment to appear
			var contents *seedrapi.FolderContents
			var targetFolderID int
			for attempt := 0; attempt < 10; attempt++ {
				contents, err = client.ListContents("0")
				if err != nil {
					return fmt.Errorf("listing files: %w", err)
				}

				// Find the folder that matches our torrent
				for _, f := range contents.Folders {
					if f.Name == title || (resp.Title != "" && f.Name == resp.Title) {
						targetFolderID = f.ID
						break
					}
				}
				if targetFolderID != 0 {
					break
				}

				// Maybe it hasn't appeared yet
				time.Sleep(2 * time.Second)
			}

			if targetFolderID == 0 {
				// Couldn't find by name — use the most recent folder
				if len(contents.Folders) > 0 {
					targetFolderID = contents.Folders[len(contents.Folders)-1].ID
					fmt.Printf("  ⚠ Could not match folder by name, using: %s\n",
						contents.Folders[len(contents.Folders)-1].Name)
				} else {
					return fmt.Errorf("no folders found after download")
				}
			}

			// Get folder contents
			folderContents, err := client.ListContents(fmt.Sprintf("%d", targetFolderID))
			if err != nil {
				return fmt.Errorf("listing folder: %w", err)
			}

			if len(folderContents.Files) == 0 {
				return fmt.Errorf("no files found in folder %q", folderContents.Name)
			}

			// ── Phase 4: Download files locally ──
			destDir := outDir
			if destDir == "" {
				destDir = "."
			}

			// Create subfolder for multi-file downloads
			if len(folderContents.Files) > 1 {
				destDir = filepath.Join(destDir, sanitizeFilename(folderContents.Name))
				if err := os.MkdirAll(destDir, 0755); err != nil {
					return fmt.Errorf("creating directory: %w", err)
				}
			}

			fmt.Printf("\n  ⇣ Downloading %d file(s) to %s\n\n", len(folderContents.Files), destDir)

			for i, f := range folderContents.Files {
				// Get download URL
				fetchResp, err := client.FetchFile(fmt.Sprintf("%d", f.FolderFileID))
				if err != nil {
					fmt.Printf("  ✗ %s: %v\n", f.Name, err)
					continue
				}
				if fetchResp.Error != "" {
					fmt.Printf("  ✗ %s: %s\n", f.Name, fetchResp.Error)
					continue
				}

				destPath := filepath.Join(destDir, f.Name)
				displayName := f.Name
				runes := []rune(displayName)
				if len(runes) > 50 {
					displayName = string(runes[:47]) + "…"
				}

				fmt.Printf("  [%d/%d] %s (%s)\n",
					i+1, len(folderContents.Files),
					displayName,
					seedrapi.FormatSize(f.Size))

				start := time.Now()
				lastUpdate := time.Now()

				err = client.DownloadFile(fetchResp.URL, destPath, func(written, total int64) {
					// Throttle updates to avoid flickering
					if time.Since(lastUpdate) < 100*time.Millisecond {
						return
					}
					lastUpdate = time.Now()

					elapsed := time.Since(start).Seconds()
					if elapsed == 0 {
						elapsed = 0.01
					}
					rate := float64(written) / elapsed
					pct := float64(0)
					if total > 0 {
						pct = float64(written) / float64(total) * 100
					}

					bar := renderCLIProgress(pct, 25)
					eta := ""
					if rate > 0 && total > 0 {
						remaining := float64(total-written) / rate
						eta = formatDuration(time.Duration(remaining) * time.Second)
					}

					fmt.Printf("\r    %s %3.0f%%  %s/s  ETA %s   ",
						bar, pct,
						seedrapi.FormatSize(int64(rate)),
						eta)
				})

				if err != nil {
					fmt.Printf("\n  ✗ Download failed: %v\n", err)
					continue
				}

				elapsed := time.Since(start).Truncate(time.Millisecond)
				fmt.Printf("\r    ✓ Done in %s%s\n",
					elapsed,
					strings.Repeat(" ", 40)) // clear remaining progress text
			}

			// ── Phase 5: Cleanup ──
			if clean {
				fmt.Printf("\n  🧹 Cleaning up from Seedr...\n")
				if err := client.DeleteFolder(fmt.Sprintf("%d", targetFolderID)); err != nil {
					fmt.Printf("  ⚠ Cleanup failed: %v\n", err)
				} else {
					fmt.Printf("  ✓ Removed from Seedr\n")
				}
			}

			fmt.Printf("\n  ✓ All done!\n\n")
			return nil
		},
	}

	cmd.Flags().StringVarP(&folderID, "folder", "f", "-1", "Target folder ID on Seedr")
	cmd.Flags().StringVarP(&outDir, "output", "o", "", "Output directory (default: current directory)")
	cmd.Flags().BoolVar(&clean, "clean", false, "Delete from Seedr after downloading")
	return cmd
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(name)
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		m := int(d.Minutes())
		s := int(d.Seconds()) % 60
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh%02dm", h, m)
}
