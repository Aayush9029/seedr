package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	seedrapi "github.com/Aayush9029/seedr/internal/api"
	"github.com/Aayush9029/seedr/internal/config"
	"github.com/Aayush9029/seedr/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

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
// If no token, prompts for login interactively.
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

			fmt.Println("Login successful! Token saved to", config.Path())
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

			if contents.Name != "" {
				fmt.Printf("📂 %s\n\n", contents.Name)
			} else {
				fmt.Println("📂 My Files\n")
			}

			for _, f := range contents.Folders {
				fmt.Printf("  📁 %-40s %10s  id:%d\n", f.Name, seedrapi.FormatSize(f.Size), f.ID)
			}
			for _, f := range contents.Files {
				icon := "📄"
				if f.PlayVideo {
					icon = "🎬"
				} else if f.PlayAudio {
					icon = "🎵"
				}
				fmt.Printf("  %s %-40s %10s  id:%d  fid:%d\n", icon, f.Name, seedrapi.FormatSize(f.Size), f.FileID, f.FolderFileID)
			}
			for _, t := range contents.Torrents {
				status := "⏳"
				if t.Progress >= 100 {
					status = "✅"
				}
				fmt.Printf("  %s %-40s %10s  %.0f%%  id:%d\n", status, t.Name, seedrapi.FormatSize(t.Size), t.Progress, t.ID)
			}

			fmt.Printf("\nStorage: %s / %s\n",
				seedrapi.FormatSize(contents.SpaceUsed),
				seedrapi.FormatSize(contents.SpaceMax))

			return nil
		},
	}
}

func addCmd() *cobra.Command {
	var folderID string

	cmd := &cobra.Command{
		Use:   "add <magnet_or_url>",
		Short: "Add a torrent by magnet link or URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			resp, err := client.AddTorrent(args[0], folderID)
			if err != nil {
				return err
			}
			if resp.Error != "" {
				return fmt.Errorf("add torrent failed: %s", resp.Error)
			}

			fmt.Printf("Added: %s\n", resp.Title)
			fmt.Printf("Torrent ID: %d\n", resp.UserTorrent)
			if resp.ProgressURL != "" {
				fmt.Printf("Progress URL: %s\n", resp.ProgressURL)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&folderID, "folder", "f", "-1", "Target folder ID")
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

			fmt.Println(resp.URL)
			return nil
		},
	}
}

func rmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <type> <id>",
		Short: "Delete a file, folder, or torrent (type: file|folder|torrent)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, client, err := ensureAuth()
			if err != nil {
				return err
			}

			itemType := args[0]
			itemID := args[1]

			switch itemType {
			case "file":
				err = client.DeleteFile(itemID)
			case "folder":
				err = client.DeleteFolder(itemID)
			case "torrent":
				err = client.DeleteTorrent(itemID)
			default:
				return fmt.Errorf("unknown type %q (use file, folder, or torrent)", itemType)
			}

			if err != nil {
				return err
			}

			fmt.Printf("Deleted %s %s\n", itemType, itemID)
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
				fmt.Println("No results found.")
				return nil
			}

			for _, f := range resp.Folders {
				fmt.Printf("  📁 %-40s %10s  id:%d\n", f.Name, seedrapi.FormatSize(f.Size), f.ID)
			}
			for _, f := range resp.Files {
				fmt.Printf("  📄 %-40s %10s  id:%d  fid:%d\n", f.Name, seedrapi.FormatSize(f.Size), f.FileID, f.FolderFileID)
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

			premiumStr := "Free"
			if mb.IsPremium != 0 {
				premiumStr = "Premium"
			}
			if settings.Account.PackageName != "" {
				premiumStr = settings.Account.PackageName
			}

			fmt.Printf("Account:   %s (%s)\n", settings.Account.Username, settings.Account.Email)
			fmt.Printf("Plan:      %s\n", premiumStr)
			fmt.Printf("Storage:   %s / %s (%.1f%%)\n",
				seedrapi.FormatSize(mb.SpaceUsed),
				seedrapi.FormatSize(mb.SpaceMax),
				float64(mb.SpaceUsed)/float64(mb.SpaceMax)*100)
			fmt.Printf("Bandwidth: %s / %s\n",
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

			fmt.Printf("Archive created!\n")
			if resp.URL != "" {
				fmt.Printf("URL: %s\n", resp.URL)
			}
			fmt.Printf("Archive ID: %d\n", resp.ArchiveID)
			return nil
		},
	}
}

func configCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show config file location",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Config directory: %s\n", config.Dir())
			fmt.Printf("Config file:      %s\n", config.Path())

			cfg, err := config.Load()
			if err != nil {
				fmt.Printf("Status: error loading config (%v)\n", err)
				return
			}

			fmt.Printf("Email:            %s\n", cfg.Email)
			if cfg.HasToken() {
				fmt.Printf("Auth:             logged in (token present)\n")
			} else {
				fmt.Printf("Auth:             not logged in\n")
			}
		},
	}
}
