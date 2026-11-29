package edstem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"strings"
)

// UploadFileFromURL asks Ed to import a file from an HTTP or HTTPS URL.
func (c *Client) UploadFileFromURL(ctx context.Context, sourceURL string) (*File, error) {
	u, err := url.Parse(sourceURL)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("edstem: expected an HTTP or HTTPS file URL without credentials")
	}
	return resource[*File](c, ctx, "POST", "/files/url", "file", map[string]string{"url": sourceURL})
}

// UploadFile posts a multipart attachment and returns its regional file metadata.
// The request is buffered in memory. The caller owns the reader.
func (c *Client) UploadFile(ctx context.Context, filename, mediaType string, src io.Reader) (*File, error) {
	if filename == "" || src == nil || strings.ContainsAny(filename+mediaType, "\r\n") {
		return nil, fmt.Errorf("edstem: invalid attachment")
	}
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "attachment", "filename": filename}))
	header.Set("Content-Type", mediaType)
	part, err := form.CreatePart(header)
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(part, src); err != nil {
		return nil, err
	}
	if err = form.Close(); err != nil {
		return nil, err
	}
	var envelope map[string]json.RawMessage
	if err = c.request(ctx, "POST", "/files", form.FormDataContentType(), &buf, &envelope); err != nil {
		return nil, err
	}
	return unpack[*File](envelope, "file")
}
