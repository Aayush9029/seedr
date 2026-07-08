package api

import (
	"fmt"
	"net/url"
	"strconv"
)

// ListContents lists the contents of a folder (default root "0").
func (c *Client) ListContents(folderID string) (*FolderContents, error) {
	if folderID == "" {
		folderID = "0"
	}
	form := url.Values{
		"func":       {"list_contents"},
		"content_id": {folderID},
	}
	var result FolderContents
	if err := c.apiPost(form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddTorrent adds a magnet link or torrent URL via the REST API.
// The legacy oauth_test add_torrent func now returns 404.
func (c *Client) AddTorrent(magnetOrURL string, folderID string) (*AddTorrentResponse, error) {
	form := url.Values{
		"magnet": {magnetOrURL},
	}
	// The REST endpoint 404s on the legacy "-1" root sentinel; omit for root.
	if folderID != "" && folderID != "-1" {
		form.Set("folder_id", folderID)
	}
	var result AddTorrentResponse
	if err := c.restPost("/torrent/magnet", form, &result); err != nil {
		return nil, err
	}
	if result.Error == "" && !bool(result.Success) && result.UserTorrent == 0 {
		return nil, fmt.Errorf("add_torrent failed: unexpected response from seedr")
	}
	return &result, nil
}

// ScanPage scans a URL for torrent links.
func (c *Client) ScanPage(pageURL string) (*ScanPageResponse, error) {
	form := url.Values{
		"func": {"scan_page"},
		"url":  {pageURL},
	}
	var result ScanPageResponse
	if err := c.apiPost(form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// FetchFile gets the download URL for a file.
func (c *Client) FetchFile(folderFileID string) (*FetchFileResponse, error) {
	form := url.Values{
		"func":           {"fetch_file"},
		"folder_file_id": {folderFileID},
	}
	var result FetchFileResponse
	if err := c.apiPost(form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateArchive requests a zip download URL for a folder via the REST API.
// The legacy create_empty_archive func was removed.
func (c *Client) CreateArchive(folderID string) (*ArchiveResponse, error) {
	id, err := strconv.Atoi(folderID)
	if err != nil {
		return nil, fmt.Errorf("invalid folder ID %q", folderID)
	}
	payload := map[string]interface{}{
		"archive_arr": []map[string]interface{}{
			{"type": "folder", "id": id},
		},
	}
	var result ArchiveResponse
	if err := c.restJSON("GET", fmt.Sprintf("/folder/%d/download", id), payload, &result); err != nil {
		return nil, err
	}
	if result.Error == "" && result.URL == "" {
		return nil, fmt.Errorf("archive failed: no URL in response")
	}
	return &result, nil
}

// SearchFiles searches for files matching a query.
func (c *Client) SearchFiles(query string) (*SearchResponse, error) {
	form := url.Values{
		"func":         {"search_files"},
		"search_query": {query},
	}
	var result SearchResponse
	if err := c.apiPost(form, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddFolder creates a new folder.
func (c *Client) AddFolder(name string) error {
	form := url.Values{
		"func": {"add_folder"},
		"name": {name},
	}
	var result GenericResponse
	return c.apiPost(form, &result)
}

// RenameFile renames a file.
func (c *Client) RenameFile(fileID string, newName string) error {
	form := url.Values{
		"func":      {"rename"},
		"file_id":   {fileID},
		"rename_to": {newName},
	}
	var result GenericResponse
	return c.apiPost(form, &result)
}

// RenameFolder renames a folder.
func (c *Client) RenameFolder(folderID string, newName string) error {
	form := url.Values{
		"func":      {"rename"},
		"folder_id": {folderID},
		"rename_to": {newName},
	}
	var result GenericResponse
	return c.apiPost(form, &result)
}

// DeleteFile deletes a file by ID.
func (c *Client) DeleteFile(fileID string) error {
	return c.deleteItem("file", fileID)
}

// DeleteFolder deletes a folder by ID.
func (c *Client) DeleteFolder(folderID string) error {
	return c.deleteItem("folder", folderID)
}

// DeleteTorrent deletes a torrent by ID.
func (c *Client) DeleteTorrent(torrentID string) error {
	return c.deleteItem("torrent", torrentID)
}

func (c *Client) deleteItem(itemType, itemID string) error {
	deleteArr := fmt.Sprintf(`[{"type":"%s","id":%s}]`, itemType, itemID)
	form := url.Values{
		"func":       {"delete"},
		"delete_arr": {deleteArr},
	}
	var result DeleteResponse
	if err := c.apiPost(form, &result); err != nil {
		return err
	}
	if result.Error != "" {
		return fmt.Errorf("delete failed: %s", result.Error)
	}
	return nil
}

// DeleteWishlist removes a wishlist item.
func (c *Client) DeleteWishlist(id string) error {
	form := url.Values{
		"func": {"remove_wishlist"},
		"id":   {id},
	}
	var result GenericResponse
	return c.apiPost(form, &result)
}

// GetSettings returns account settings.
func (c *Client) GetSettings() (*SettingsResponse, error) {
	params := url.Values{
		"func": {"get_settings"},
	}
	var result SettingsResponse
	if err := c.apiGet(params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMemoryBandwidth returns storage and bandwidth info.
func (c *Client) GetMemoryBandwidth() (*MemoryBandwidthResponse, error) {
	params := url.Values{
		"func": {"get_memory_bandwidth"},
	}
	var result MemoryBandwidthResponse
	if err := c.apiGet(params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTorrentProgress fetches progress for an active torrent.
func (c *Client) GetTorrentProgress(progressURL string) (*TorrentProgress, error) {
	cleanURL := stripCallback(progressURL)
	var result TorrentProgress
	if err := c.httpGet(cleanURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
