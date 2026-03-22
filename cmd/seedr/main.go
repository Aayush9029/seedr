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
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var version = "0.3.0"

// ── CLI colors ──

var (
	cGreen  = lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E3A1"))
	cRed    = lipgloss.NewStyle().Foreground(lipgloss.Color("#F38BA8"))
	cYellow = lipgloss.NewStyle().Foreground(lipgloss.Color("#F9E2AF"))
	cBlue   = lipgloss.NewStyle().Foreground(lipgloss.Color("#89B4FA"))
	cCyan   = lipgloss.NewStyle().Foreground(lipgloss.Color("#94E2D5"))
	cPurple = lipgloss.NewStyle().Foreground(lipgloss.Color("#CBA6F7"))
	cDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C7086"))
	cWhite  = lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
	cBold   = lipgloss.NewStyle().Bold(true)
)

func ok(msg string) string   { return cGreen.Render("✓ " + msg) }
func warn(msg string) string { return cYellow.Render("⚠ " + msg) }
func fail(msg string) string { return cRed.Render("✗ " + msg) }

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

// ── Auth ──

func ensureAuth() (*config.Config, *seedrapi.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("loading config: %w", err)
	}

	client := seedrapi.NewClient(cfg)

	if !cfg.HasToken() {
		fmt.Println(cYellow.Render("No saved token. Please login."))
		if err := interactiveLogin(cfg, client); err != nil {
			return nil, nil, err
		}
	}

	return cfg, client, nil
}

func interactiveLogin(cfg *config.Config, client *seedrapi.Client) error {
	reader := bufio.NewReader(os.Stdin)

	email := cfg.Email
	fmt.Printf("%s [%s]: ", cPurple.Render("Email"), email)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line != "" {
		email = line
	}

	fmt.Printf("%s: ", cPurple.Render("Password"))
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	if err := client.Login(email, password); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	fmt.Println(ok("Login successful! Token saved."))
	return nil
}

// ── Commands ──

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
				fmt.Printf("%s [%s]: ", cPurple.Render("Email"), email)
				line, _ := reader.ReadString('\n')
				line = strings.TrimSpace(line)
				if line != "" {
					email = line
				}
				fmt.Printf("%s: ", cPurple.Render("Password"))
				pw, _ := reader.ReadString('\n')
				password = strings.TrimSpace(pw)
			}

			if err := client.Login(email, password); err != nil {
				return err
			}

			fmt.Println(ok("Logged in. Token saved to " + config.Path()))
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
			fmt.Printf("\n  %s\n\n", cPurple.Bold(true).Render(name))

			empty := true

			for _, f := range contents.Folders {
				empty = false
				fmt.Printf("  %s %-55s  %s  %s\n",
					cCyan.Render(""),
					cCyan.Bold(true).Render(f.Name),
					cDim.Render(seedrapi.FormatSize(f.Size)),
					cDim.Render(fmt.Sprintf("id:%d", f.ID)))
			}
			for _, f := range contents.Files {
				empty = false
				icon := ""
				if f.PlayVideo {
					icon = ""
				} else if f.PlayAudio {
					icon = ""
				}
				fmt.Printf("  %s %-55s  %s  %s\n",
					cWhite.Render(icon),
					cWhite.Render(f.Name),
					cDim.Render(seedrapi.FormatSize(f.Size)),
					cDim.Render(fmt.Sprintf("id:%d", f.FolderFileID)))
			}
			for _, t := range contents.Torrents {
				empty = false
				if t.Progress >= 100 {
					fmt.Printf("  %s %-55s  %s  %s\n",
						cGreen.Render(""),
						cGreen.Render(t.Name),
						cDim.Render(seedrapi.FormatSize(t.Size)),
						cDim.Render(fmt.Sprintf("id:%d", t.ID)))
				} else {
					bar := renderColorProgress(float64(t.Progress), 15)
					fmt.Printf("  %s %-55s  %s %s  %s\n",
						cYellow.Render(""),
						cYellow.Render(t.Name),
						bar,
						cYellow.Render(fmt.Sprintf("%.0f%%", t.Progress)),
						cDim.Render(fmt.Sprintf("id:%d", t.ID)))
				}
			}

			if empty {
				fmt.Println("  " + cDim.Render("(empty)"))
			}

			pct := float64(0)
			if contents.SpaceMax > 0 {
				pct = float64(contents.SpaceUsed) / float64(contents.SpaceMax) * 100
			}
			bar := renderColorProgress(pct, 20)
			fmt.Printf("\n  %s %s %s / %s (%s)\n\n",
				cDim.Render("Storage:"),
				bar,
				cBlue.Render(seedrapi.FormatSize(contents.SpaceUsed)),
				cBlue.Render(seedrapi.FormatSize(contents.SpaceMax)),
				cDim.Render(fmt.Sprintf("%.0f%%", pct)))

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

			// Check space before adding
			mb, _ := client.GetMemoryBandwidth()
			if mb != nil {
				free := mb.SpaceMax - mb.SpaceUsed
				fmt.Printf("  %s %s free\n",
					cDim.Render("Space:"),
					cBlue.Render(seedrapi.FormatSize(free)))
			}

			resp, err := client.AddTorrent(input, folderID)
			if err != nil {
				return fmt.Errorf("failed to add torrent: %w", err)
			}
			if resp.Error != "" {
				if strings.Contains(strings.ToLower(resp.Error), "space") ||
					strings.Contains(strings.ToLower(resp.Error), "storage") ||
					strings.Contains(strings.ToLower(resp.Error), "full") {
					freeStr := ""
					if mb != nil {
						freeStr = fmt.Sprintf(" (have %s free)", seedrapi.FormatSize(mb.SpaceMax-mb.SpaceUsed))
					}
					return fmt.Errorf("not enough space on Seedr%s — delete files with 'seedr rm' first", freeStr)
				}
				return fmt.Errorf("%s", resp.Error)
			}

			title := resp.Title
			if title == "" {
				title = magnetDisplayName(input)
			}

			fmt.Println(ok(title))

			if !watch {
				return nil
			}

			return pollServerDownload(client, title)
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
				fmt.Printf("  %s %s\n", cWhite.Render(resp.Name), cDim.Render("("+seedrapi.FormatSize(resp.Size)+")"))
			}
			fmt.Println(resp.URL)
			return nil
		},
	}
}

func rmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <id>",
		Short: "Delete an item by ID (auto-detects type)",
		Long: `Delete a file, folder, or torrent from your Seedr account.
The type is auto-detected by scanning your files.

Examples:
  seedr rm 1414306318`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			itemID := args[0]

			// Auto-detect type by scanning root contents
			contents, err := client.ListContents("0")
			if err != nil {
				return fmt.Errorf("listing files: %w", err)
			}

			var itemType, itemName string

			for _, f := range contents.Folders {
				if fmt.Sprintf("%d", f.ID) == itemID {
					itemType = "folder"
					itemName = f.Name
					break
				}
			}
			if itemType == "" {
				for _, f := range contents.Files {
					if fmt.Sprintf("%d", f.FolderFileID) == itemID || fmt.Sprintf("%d", f.FileID) == itemID {
						itemType = "file"
						itemName = f.Name
						break
					}
				}
			}
			if itemType == "" {
				for _, t := range contents.Torrents {
					if fmt.Sprintf("%d", t.ID) == itemID {
						itemType = "torrent"
						itemName = t.Name
						break
					}
				}
			}

			if itemType == "" {
				return fmt.Errorf("no item with id %s found — check 'seedr ls'", itemID)
			}

			switch itemType {
			case "file":
				err = client.DeleteFile(itemID)
			case "folder":
				err = client.DeleteFolder(itemID)
			case "torrent":
				err = client.DeleteTorrent(itemID)
			}

			if err != nil {
				return err
			}

			fmt.Println(ok(fmt.Sprintf("Deleted %s: %s", itemType, itemName)))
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
				fmt.Println("  " + cDim.Render(fmt.Sprintf("No results for %q", query)))
				return nil
			}

			fmt.Printf("\n  %s %s\n\n",
				cPurple.Render(""),
				cPurple.Bold(true).Render(fmt.Sprintf("Results for %q", query)))

			for _, f := range resp.Folders {
				fmt.Printf("  %s %-50s  %s  %s\n",
					cCyan.Render(""),
					cCyan.Render(f.Name),
					cDim.Render(seedrapi.FormatSize(f.Size)),
					cDim.Render(fmt.Sprintf("id:%d", f.ID)))
			}
			for _, f := range resp.Files {
				fmt.Printf("  %s %-50s  %s  %s\n",
					cWhite.Render(""),
					cWhite.Render(f.Name),
					cDim.Render(seedrapi.FormatSize(f.Size)),
					cDim.Render(fmt.Sprintf("id:%d", f.FolderFileID)))
			}
			fmt.Println()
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
			bar := renderColorProgress(pct, 20)

			fmt.Println()
			fmt.Printf("  %s  %s %s\n",
				cDim.Render("Account:"),
				cWhite.Render(settings.Account.Username),
				cDim.Render("("+settings.Account.Email+")"))
			fmt.Printf("  %s     %s\n",
				cDim.Render("Plan:"),
				cPurple.Render(plan))
			fmt.Printf("  %s  %s %s / %s (%s)\n",
				cDim.Render("Storage:"),
				bar,
				cBlue.Render(seedrapi.FormatSize(mb.SpaceUsed)),
				cBlue.Render(seedrapi.FormatSize(mb.SpaceMax)),
				cDim.Render(fmt.Sprintf("%.0f%%", pct)))
			fmt.Printf("  %s    %s / %s\n",
				cDim.Render("Band:"),
				cBlue.Render(seedrapi.FormatSize(mb.BandwidthUsed)),
				cBlue.Render(seedrapi.FormatSize(mb.BandwidthMax)))
			fmt.Println()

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

			fmt.Println(ok("Archive created"))
			if resp.URL != "" {
				fmt.Println("  " + resp.URL)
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
				fmt.Println(fail(err.Error()))
				return
			}

			fmt.Println()
			fmt.Printf("  %s  %s\n", cDim.Render("Config:"), cWhite.Render(config.Path()))
			fmt.Printf("  %s   %s\n", cDim.Render("Email:"), cWhite.Render(cfg.Email))
			if cfg.HasToken() {
				fmt.Printf("  %s    %s\n", cDim.Render("Auth:"), cGreen.Render("● logged in"))
			} else {
				fmt.Printf("  %s    %s\n", cDim.Render("Auth:"), cRed.Render("○ not logged in"))
			}
			fmt.Println()
		},
	}
}

// ── Proxy command ──

func proxyCmd() *cobra.Command {
	var folderID string
	var outDir string
	var clean bool

	cmd := &cobra.Command{
		Use:   "proxy <magnet_or_url>",
		Short: "Add torrent, wait for server download, then download files locally",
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

			// ── Phase 1: Check space ──
			mb, err := client.GetMemoryBandwidth()
			if err == nil {
				freeSpace := mb.SpaceMax - mb.SpaceUsed
				fmt.Printf("\n  %s %s free of %s\n",
					cDim.Render("Space:"),
					cBlue.Render(seedrapi.FormatSize(freeSpace)),
					cBlue.Render(seedrapi.FormatSize(mb.SpaceMax)))
			}

			// ── Phase 2: Add torrent ──
			fmt.Printf("  %s\n", cYellow.Render("⇡ Adding torrent..."))

			resp, err := client.AddTorrent(input, folderID)
			if err != nil {
				return fmt.Errorf("failed to add torrent: %w", err)
			}
			if resp.Error != "" {
				errLower := strings.ToLower(resp.Error)
				if strings.Contains(errLower, "space") ||
					strings.Contains(errLower, "storage") ||
					strings.Contains(errLower, "full") ||
					strings.Contains(errLower, "not_enough") {
					freeStr := ""
					if mb != nil {
						freeStr = seedrapi.FormatSize(mb.SpaceMax - mb.SpaceUsed)
					}
					fmt.Println()
					fmt.Println("  " + fail("Not enough space on Seedr"))
					if freeStr != "" {
						fmt.Printf("  %s %s free of %s\n",
							cDim.Render("Available:"),
							cRed.Render(freeStr),
							cBlue.Render(seedrapi.FormatSize(mb.SpaceMax)))
					}
					fmt.Printf("  %s\n\n", cDim.Render("Delete files with 'seedr rm' or use 'seedr ls' to see what's using space"))
					return fmt.Errorf("not enough space")
				}
				return fmt.Errorf("%s", resp.Error)
			}

			if resp.Title != "" {
				title = resp.Title
			}
			fmt.Printf("  %s\n\n", ok(title))

			// ── Phase 3: Poll server-side download via ListContents ──
			fmt.Printf("  %s\n\n", cCyan.Render("⇣ Seedr is downloading..."))

			start := time.Now()
			prevFolderCount := -1

			// Get initial folder count
			initContents, _ := client.ListContents("0")
			if initContents != nil {
				prevFolderCount = len(initContents.Folders)
			}

			for {
				contents, err := client.ListContents("0")
				if err != nil {
					time.Sleep(3 * time.Second)
					continue
				}

				// Look for our torrent in the active torrents list
				found := false
				for _, t := range contents.Torrents {
					found = true
					elapsed := time.Since(start).Truncate(time.Second)
					bar := renderColorProgress(float64(t.Progress), 30)
					rate := seedrapi.FormatSize(t.DownloadRate) + "/s"

					if t.Name != "" {
						title = t.Name
					}

					fmt.Printf("\r    %s %s  ↓ %-12s S:%-4d %s",
						bar,
						cWhite.Render(fmt.Sprintf("%3.0f%%", t.Progress)),
						cBlue.Render(rate),
						t.Seeders,
						cDim.Render(elapsed.String()))

					break // first match
				}

				// If no active torrent and we have more folders than before → done
				if !found {
					if prevFolderCount >= 0 && len(contents.Folders) > prevFolderCount {
						fmt.Printf("\n\n  %s\n", ok("Server download complete"))
						break
					}
					// Also done if no torrents and folders exist (first-time or single)
					if len(contents.Folders) > 0 && len(contents.Torrents) == 0 {
						fmt.Printf("\n\n  %s\n", ok("Server download complete"))
						break
					}
				}

				time.Sleep(3 * time.Second)
			}

			// ── Phase 4: Find the downloaded folder ──
			fmt.Printf("  %s\n", cDim.Render("Finding files..."))

			var contents *seedrapi.FolderContents
			var targetFolderID int
			for attempt := 0; attempt < 15; attempt++ {
				contents, err = client.ListContents("0")
				if err != nil {
					time.Sleep(2 * time.Second)
					continue
				}

				// Find folder matching our torrent title
				for _, f := range contents.Folders {
					if f.Name == title || (resp.Title != "" && f.Name == resp.Title) {
						targetFolderID = f.ID
						break
					}
				}
				if targetFolderID != 0 {
					break
				}

				// Fallback: newest folder (highest ID)
				if len(contents.Folders) > 0 {
					best := contents.Folders[0]
					for _, f := range contents.Folders[1:] {
						if f.ID > best.ID {
							best = f
						}
					}
					targetFolderID = best.ID
					title = best.Name
					break
				}

				time.Sleep(2 * time.Second)
			}

			if targetFolderID == 0 {
				return fmt.Errorf("no folders found after download")
			}

			// Get folder contents
			folderContents, err := client.ListContents(fmt.Sprintf("%d", targetFolderID))
			if err != nil {
				return fmt.Errorf("listing folder: %w", err)
			}

			if len(folderContents.Files) == 0 {
				return fmt.Errorf("no files in folder %q", folderContents.Name)
			}

			// ── Phase 5: Download files locally ──
			destDir := outDir
			if destDir == "" {
				destDir = "."
			}

			if len(folderContents.Files) > 1 {
				destDir = filepath.Join(destDir, sanitizeFilename(folderContents.Name))
				if err := os.MkdirAll(destDir, 0755); err != nil {
					return fmt.Errorf("creating directory: %w", err)
				}
			}

			var totalSize int64
			for _, f := range folderContents.Files {
				totalSize += f.Size
			}

			fmt.Printf("\n  %s %d file(s), %s → %s\n\n",
				cCyan.Render("⇣"),
				len(folderContents.Files),
				cBlue.Render(seedrapi.FormatSize(totalSize)),
				cWhite.Render(destDir))

			for i, f := range folderContents.Files {
				fetchResp, err := client.FetchFile(fmt.Sprintf("%d", f.FolderFileID))
				if err != nil {
					fmt.Println("  " + fail(fmt.Sprintf("%s: %v", f.Name, err)))
					continue
				}
				if fetchResp.Error != "" {
					fmt.Println("  " + fail(fmt.Sprintf("%s: %s", f.Name, fetchResp.Error)))
					continue
				}

				destPath := filepath.Join(destDir, f.Name)
				displayName := f.Name
				runes := []rune(displayName)
				if len(runes) > 50 {
					displayName = string(runes[:47]) + "…"
				}

				fmt.Printf("  %s %s %s\n",
					cDim.Render(fmt.Sprintf("[%d/%d]", i+1, len(folderContents.Files))),
					cWhite.Render(displayName),
					cDim.Render("("+seedrapi.FormatSize(f.Size)+")"))

				dlStart := time.Now()
				lastUpdate := time.Now()

				err = client.DownloadFile(fetchResp.URL, destPath, func(written, total int64) {
					if time.Since(lastUpdate) < 150*time.Millisecond {
						return
					}
					lastUpdate = time.Now()

					elapsed := time.Since(dlStart).Seconds()
					if elapsed < 0.01 {
						elapsed = 0.01
					}
					rate := float64(written) / elapsed
					pct := float64(0)
					if total > 0 {
						pct = float64(written) / float64(total) * 100
					}

					bar := renderColorProgress(pct, 25)
					eta := ""
					if rate > 0 && total > 0 {
						remaining := float64(total-written) / rate
						eta = formatDuration(time.Duration(remaining) * time.Second)
					}

					fmt.Printf("\r    %s %s  %s  ETA %s   ",
						bar,
						cWhite.Render(fmt.Sprintf("%3.0f%%", pct)),
						cBlue.Render(seedrapi.FormatSize(int64(rate))+"/s"),
						cDim.Render(eta))
				})

				if err != nil {
					fmt.Println("\n  " + fail(fmt.Sprintf("Download failed: %v", err)))
					continue
				}

				elapsed := time.Since(dlStart).Truncate(time.Millisecond)
				fmt.Printf("\r    %s%s\n",
					ok(fmt.Sprintf("Done in %s", elapsed)),
					strings.Repeat(" ", 40))
			}

			// ── Phase 6: Cleanup ──
			if clean {
				fmt.Printf("\n  %s\n", cDim.Render("Cleaning up from Seedr..."))
				if err := client.DeleteFolder(fmt.Sprintf("%d", targetFolderID)); err != nil {
					fmt.Println("  " + warn(fmt.Sprintf("Cleanup failed: %v", err)))
				} else {
					fmt.Println("  " + ok("Removed from Seedr"))
				}
			}

			fmt.Printf("\n  %s\n\n", ok("All done!"))
			return nil
		},
	}

	cmd.Flags().StringVarP(&folderID, "folder", "f", "-1", "Target folder ID on Seedr")
	cmd.Flags().StringVarP(&outDir, "output", "o", "", "Output directory (default: current directory)")
	cmd.Flags().BoolVar(&clean, "clean", false, "Delete from Seedr after downloading")
	return cmd
}

// ── Helpers ──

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

func renderColorProgress(pct float64, width int) string {
	filled := int(pct / 100 * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	return cGreen.Render(strings.Repeat("█", filled)) +
		cDim.Render(strings.Repeat("░", empty))
}

func pollServerDownload(client *seedrapi.Client, title string) error {
	fmt.Printf("\n  %s\n\n", cCyan.Render("⇣ Waiting for server download..."))

	start := time.Now()

	for {
		contents, err := client.ListContents("0")
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		found := false
		for _, t := range contents.Torrents {
			found = true
			elapsed := time.Since(start).Truncate(time.Second)
			bar := renderColorProgress(float64(t.Progress), 30)
			rate := seedrapi.FormatSize(t.DownloadRate) + "/s"

			fmt.Printf("\r    %s %s  ↓ %-12s S:%-4d %s",
				bar,
				cWhite.Render(fmt.Sprintf("%3.0f%%", t.Progress)),
				cBlue.Render(rate),
				t.Seeders,
				cDim.Render(elapsed.String()))

			break
		}

		if !found && len(contents.Folders) > 0 {
			fmt.Printf("\n\n  %s\n", ok("Server download complete"))
			return nil
		}

		time.Sleep(3 * time.Second)
	}
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	return replacer.Replace(name)
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
}
