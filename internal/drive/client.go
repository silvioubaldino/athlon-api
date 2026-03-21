package drive

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// Client wraps the Google Drive API service.
type Client struct {
	service *drive.Service
}

// NewClient initializes a new Google Drive API client using Application Default Credentials (ADC).
// It requires the GOOGLE_APPLICATION_CREDENTIALS environment variable to be set,
// or you can pass optional JSON credentials file path or bytes.
func NewClient(ctx context.Context, opts ...option.ClientOption) (*Client, error) {
	srv, err := drive.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize Google Drive service: %w", err)
	}
	return &Client{service: srv}, nil
}

// FileMetadata represents the metadata of a Google Drive file.
type FileMetadata struct {
	ID          string
	Name        string
	MimeType    string
	WebViewLink string
	Thumbnail   string
}

// GetFileMetadata retrieves basic metadata for a given file ID from Google Drive.
// It explicitly asks for the fields we need, including thumbnailLink.
func (c *Client) GetFileMetadata(ctx context.Context, fileID string) (*FileMetadata, error) {
	file, err := c.service.Files.Get(fileID).
		Fields("id, name, mimeType, webViewLink, thumbnailLink").
		Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get file metadata (id: %s): %w", fileID, err)
	}

	return &FileMetadata{
		ID:          file.Id,
		Name:        file.Name,
		MimeType:    file.MimeType,
		WebViewLink: file.WebViewLink,
		Thumbnail:   file.ThumbnailLink,
	}, nil
}

// ExtractFileID attempts to parse a Google Drive file ID from a standard URL.
func ExtractFileID(url string) (string, error) {
	// e.g., https://drive.google.com/file/d/1XyZ.../view
	parts := strings.Split(url, "/")
	for i, p := range parts {
		if p == "d" && i+1 < len(parts) {
			return parts[i+1], nil
		}
	}
	// e.g., https://drive.google.com/open?id=1XyZ...
	if strings.Contains(url, "id=") {
		split := strings.Split(url, "id=")
		if len(split) > 1 {
			idPart := strings.Split(split[1], "&")[0]
			return idPart, nil
		}
	}

	return "", fmt.Errorf("could not extract file ID from URL")
}
