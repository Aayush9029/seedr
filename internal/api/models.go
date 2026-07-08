package api

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexFloat handles JSON values that can be either a number or a string.
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(data []byte) error {
	var num float64
	if err := json.Unmarshal(data, &num); err == nil {
		*f = FlexFloat(num)
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		n, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return fmt.Errorf("cannot parse %q as float", str)
		}
		*f = FlexFloat(n)
		return nil
	}
	return fmt.Errorf("cannot unmarshal %s into FlexFloat", string(data))
}

// AuthResponse is returned by login and token refresh.
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Error        string `json:"error,omitempty"`
	ErrorDesc    string `json:"error_description,omitempty"`
}

// FolderContents is the response from list_contents.
type FolderContents struct {
	Result    interface{} `json:"result"`
	Code      int         `json:"code"`
	FolderID  int         `json:"folder_id"`
	Name      string      `json:"name"`
	Fullname  string      `json:"fullname"`
	Size      int64       `json:"size"`
	ParentID  int         `json:"parent"`
	Type      string      `json:"type"`
	Folders   []Folder    `json:"folders"`
	Files     []File      `json:"files"`
	Torrents  []Torrent   `json:"torrents"`
	Timestamp string      `json:"timestamp"`
	SpaceMax  int64       `json:"space_max"`
	SpaceUsed int64       `json:"space_used"`
}

// Folder represents a seedr folder.
type Folder struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Fullname string `json:"fullname"`
	Size     int64  `json:"size"`
	IsShared bool   `json:"is_shared"`
	LastUpdate string `json:"last_update"`
}

// File represents a seedr file.
type File struct {
	FileID       int    `json:"file_id"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	FolderID     int    `json:"folder_id"`
	FolderFileID int    `json:"folder_file_id"`
	Hash         string `json:"hash"`
	PlayAudio    bool   `json:"play_audio"`
	PlayVideo    bool   `json:"play_video"`
	StreamAudio  bool   `json:"stream_audio"`
	StreamVideo  bool   `json:"stream_video"`
}

// Torrent represents an active/completed torrent.
type Torrent struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	Hash         string    `json:"hash"`
	Progress     FlexFloat `json:"progress"`
	DownloadRate int64     `json:"download_rate"`
	UploadRate   int64     `json:"upload_rate"`
	Seeders      int       `json:"seeders"`
	Leechers     int       `json:"leechers"`
	ProgressURL  string    `json:"progress_url"`
	Stopped      int       `json:"stopped"`
	Warnings     []string  `json:"warnings"`
}

// AddTorrentResponse is returned by add_torrent.
type AddTorrentResponse struct {
	Result      interface{} `json:"result"`
	Code        int         `json:"code"`
	Success     FlexBool    `json:"success"`
	UserTorrent int         `json:"user_torrent_id"`
	Title       string      `json:"title"`
	TorrentHash string      `json:"torrent_hash"`
	ProgressURL string      `json:"progress_url"`
	Error       string      `json:"error,omitempty"`
}

// TorrentProgress is the progress response for an active torrent.
type TorrentProgress struct {
	URL      string  `json:"url"`
	Progress int     `json:"progress"`
	Rate     int64   `json:"rate"`
	Seeders  int     `json:"seeders"`
	Title    string  `json:"title"`
	Stopped  bool    `json:"stopped"`
	Warnings []string `json:"warnings"`
}

// FetchFileResponse is returned by fetch_file.
type FetchFileResponse struct {
	Result interface{} `json:"result"`
	Code   int         `json:"code"`
	URL    string      `json:"url"`
	Name   string      `json:"name"`
	Size   int64       `json:"size"`
	Error  string      `json:"error,omitempty"`
}

// ArchiveResponse is returned by create_empty_archive.
type ArchiveResponse struct {
	Result    interface{} `json:"result"`
	Code      int         `json:"code"`
	ArchiveID int         `json:"archive_id"`
	URL       string      `json:"url"`
	Error     string      `json:"error,omitempty"`
}

// SearchResponse is returned by search_files.
type SearchResponse struct {
	Result  interface{}  `json:"result"`
	Code    int          `json:"code"`
	Folders []Folder     `json:"folders"`
	Files   []File       `json:"files"`
	Error   string       `json:"error,omitempty"`
}

// SettingsResponse is returned by get_settings.
type SettingsResponse struct {
	Result  interface{}    `json:"result"`
	Code    int            `json:"code"`
	Account AccountInfo    `json:"account"`
	Error   string         `json:"error,omitempty"`
}

// FlexBool accepts JSON booleans or numbers; the Seedr API has returned both.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	switch s {
	case "true":
		*b = true
	case "false", "null":
		*b = false
	default:
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("FlexBool: cannot parse %q", s)
		}
		*b = n != 0
	}
	return nil
}

// AccountInfo contains user account details.
type AccountInfo struct {
	Username    string   `json:"username"`
	UserID      int      `json:"user_id"`
	Premium     FlexBool `json:"premium"`
	PackageName string `json:"package_name"`
	Email       string `json:"email"`
	SpaceUsed   int64  `json:"space_used"`
	SpaceMax    int64  `json:"space_max"`
}

// MemoryBandwidthResponse is returned by get_memory_bandwidth.
type MemoryBandwidthResponse struct {
	Result        interface{} `json:"result"`
	Code          int         `json:"code"`
	BandwidthUsed int64       `json:"bandwidth_used"`
	BandwidthMax  int64       `json:"bandwidth_max"`
	SpaceUsed     int64       `json:"space_used"`
	SpaceMax      int64       `json:"space_max"`
	IsPremium     FlexBool    `json:"is_premium"`
	Error         string      `json:"error,omitempty"`
}

// DeleteResponse is returned by delete operations.
type DeleteResponse struct {
	Result interface{} `json:"result"`
	Code   int         `json:"code"`
	Error  string      `json:"error,omitempty"`
}

// ScanPageResponse is returned by scan_page.
type ScanPageResponse struct {
	Result   interface{} `json:"result"`
	Code     int         `json:"code"`
	Torrents []struct {
		Title string `json:"title"`
		URL   string `json:"url"`
		Seeds int    `json:"seeds"`
	} `json:"torrents"`
	Error string `json:"error,omitempty"`
}

// GenericResponse for simple result/error checking.
type GenericResponse struct {
	Result interface{} `json:"result"`
	Code   int         `json:"code"`
	Error  string      `json:"error,omitempty"`
}
