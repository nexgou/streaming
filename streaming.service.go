// Package streaming provides chunked file and byte-stream responses for Nexgou.
//
// Usage:
//
//	func (c *MediaController) StreamFile(ctx *nexgou.Context) error {
//	    return c.stream.ServeFile(ctx, "/videos/demo.mp4")
//	}
//
//	func (c *MediaController) StreamReader(ctx *nexgou.Context) error {
//	    r, _ := os.Open("large.csv")
//	    defer r.Close()
//	    return c.stream.Pipe(ctx, r, "text/csv", "export.csv")
//	}
package streaming

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/logger"
)

// StreamingService streams files and arbitrary readers as HTTP responses.
// It supports HTTP range requests (partial content / resume downloads).
type StreamingService struct {
	log *logger.ScopedLogger
}

// NewStreamingService creates a new StreamingService.
// Depends on *logger.LoggerService.
func NewStreamingService(log *logger.LoggerService) *StreamingService {
	return &StreamingService{log: log.WithContext("StreamingService")}
}

// ServeFile serves a file from the local filesystem using Go's net/http.ServeFile,
// which automatically handles range requests, ETags, and Last-Modified headers.
func (s *StreamingService) ServeFile(ctx *common.Context, filePath string) error {
	http.ServeFile(ctx.Writer, ctx.Request, filePath)
	return nil
}

// ServeFileAttachment serves a file as a downloadable attachment.
// The browser will prompt the user to save the file with the given downloadName.
func (s *StreamingService) ServeFileAttachment(ctx *common.Context, filePath, downloadName string) error {
	ctx.Writer.Header().Set("Content-Disposition",
		`attachment; filename="`+sanitizeFilename(downloadName)+`"`)
	http.ServeFile(ctx.Writer, ctx.Request, filePath)
	return nil
}

// Pipe streams an arbitrary io.Reader to the client.
// contentType sets the Content-Type header (e.g. "text/csv").
// downloadName, if non-empty, sets the Content-Disposition attachment header.
func (s *StreamingService) Pipe(ctx *common.Context, r io.Reader, contentType, downloadName string) error {
	if contentType != "" {
		ctx.Writer.Header().Set("Content-Type", contentType)
	}
	if downloadName != "" {
		ctx.Writer.Header().Set("Content-Disposition",
			`attachment; filename="`+sanitizeFilename(downloadName)+`"`)
	}
	ctx.Writer.Header().Set("Transfer-Encoding", "chunked")
	ctx.Writer.Header().Set("X-Content-Type-Options", "nosniff")
	_, err := io.Copy(ctx.Writer, r)
	return err
}

// ServeBytes serves a byte slice as a file download.
func (s *StreamingService) ServeBytes(ctx *common.Context, data []byte, contentType, downloadName string) error {
	if contentType != "" {
		ctx.Writer.Header().Set("Content-Type", contentType)
	}
	if downloadName != "" {
		ctx.Writer.Header().Set("Content-Disposition",
			`attachment; filename="`+sanitizeFilename(downloadName)+`"`)
	}
	ctx.Writer.Header().Set("Content-Length", strconv.Itoa(len(data)))
	ctx.Writer.WriteHeader(http.StatusOK)
	_, err := ctx.Writer.Write(data)
	return err
}

// OpenAndPipe opens a local file and pipes it to the client, then closes it.
// Unlike ServeFile, this does not support range requests but works with any io.Writer.
func (s *StreamingService) OpenAndPipe(ctx *common.Context, filePath, contentType string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return s.Pipe(ctx, f, contentType, filepath.Base(filePath))
}

// sanitizeFilename removes characters that could break Content-Disposition headers.
func sanitizeFilename(name string) string {
	safe := make([]byte, 0, len(name))
	for _, b := range []byte(name) {
		if b == '"' || b == '\\' || b == '\n' || b == '\r' {
			continue
		}
		safe = append(safe, b)
	}
	return string(safe)
}
