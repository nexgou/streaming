# Streaming Module

Stream files and arbitrary readers as HTTP responses. Supports HTTP range requests, partial content, and downloadable attachments.

## When to use

Use `StreamingModule` to:

- Serve large files (videos, PDFs, archives) without loading them into memory
- Implement resumable downloads with HTTP range request support
- Stream generated data (CSV exports, reports) directly from a reader
- Force file download with a `Content-Disposition: attachment` header

## Configuration

No environment variables required.

## API Reference

### `StreamingService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `ServeFile` | `(ctx, filePath string) error` | Serve a local file with full range/ETag support |
| `ServeFileAttachment` | `(ctx, filePath, downloadName string) error` | Serve as a forced download with a custom filename |
| `Pipe` | `(ctx, r io.Reader, contentType, downloadName string) error` | Stream any `io.Reader` to the client |
| `ServeBytes` | `(ctx, data []byte, contentType, downloadName string) error` | Send a byte slice as a file response |
| `OpenAndPipe` | `(ctx, filePath, contentType string) error` | Open a file and pipe it (no range support) |

## Practical Usage

### 1. Serve a video file with range support

```go
func (c *MediaController) StreamVideo(ctx *nexgou.Context) error {
    id := ctx.Param("id")
    path := fmt.Sprintf("./media/videos/%s.mp4", id)
    return c.stream.ServeFile(ctx, path)
}
```

The browser can seek to any position and downloads resume automatically.

### 2. Force download of a PDF

```go
func (c *ReportController) DownloadReport(ctx *nexgou.Context) error {
    reportPath := "./reports/2025-annual.pdf"
    return c.stream.ServeFileAttachment(ctx, reportPath, "annual-report-2025.pdf")
}
```

### 3. Stream a generated CSV export

```go
func (c *ExportController) ExportUsers(ctx *nexgou.Context) error {
    pr, pw := io.Pipe()

    go func() {
        defer pw.Close()
        users, _ := c.users.FindAll()
        w := csv.NewWriter(pw)
        w.Write([]string{"id", "name", "email"})
        for _, u := range users {
            w.Write([]string{u.ID, u.Name, u.Email})
        }
        w.Flush()
    }()

    return c.stream.Pipe(ctx, pr, "text/csv", "users-export.csv")
}
```

### 4. Send in-memory bytes as a download

```go
func (c *QRController) GenerateQR(ctx *nexgou.Context) error {
    qrBytes := generateQRCode(ctx.Param("text"))
    return c.stream.ServeBytes(ctx, qrBytes, "image/png", "qrcode.png")
}
```

### 5. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports:     []nexgou.IModule{nexgou.LogModule, nexgou.StreamingModule},
    Controllers: []any{NewMediaController, NewExportController},
})
```

---

# Módulo Streaming

Streaming de archivos y readers con soporte de range requests (reanudación de descargas).

## Cuándo usarlo

Usa `StreamingModule` cuando necesites:

- Servir archivos grandes sin cargarlos completamente en memoria
- Soporte de range requests para reproductores de vídeo/audio y descargas reanudables
- Forzar descarga con `Content-Disposition: attachment`
- Transmitir la salida de cualquier `io.Reader` a la respuesta HTTP

## Configuración

No requiere variables de entorno.

## Referencia de API

### `StreamingService`

| Método | Firma | Descripción |
|--------|-------|-------------|
| `ServeFile` | `(ctx, path string)` | Servir un archivo con range request y cabeceras automáticas |
| `ServeFileAttachment` | `(ctx, path, filename string)` | Servir como descarga (`Content-Disposition: attachment`) |
| `ServeBytes` | `(ctx, data []byte, contentType string)` | Servir bytes directamente |
| `Pipe` | `(ctx, reader io.Reader, contentType string)` | Transmitir desde un reader |

## Uso práctico

### 1. Servir un archivo estático

```go
func (c *FileController) Download(ctx *nexgou.Context) {
    id := ctx.Param("id")
    path := filepath.Join("storage", id+".pdf")
    c.streaming.ServeFile(ctx, path)
}
```

### 2. Forzar descarga con nombre personalizado

```go
func (c *ReportController) Export(ctx *nexgou.Context) {
    path := generateReport()
    c.streaming.ServeFileAttachment(ctx, path, "reporte-mensual.pdf")
}
```

### 3. Streaming desde un reader (vídeo, audio)

```go
func (c *MediaController) Stream(ctx *nexgou.Context) {
    id := ctx.Param("id")
    reader, err := c.storage.Open(id)
    if err != nil {
        ctx.JSON(404, map[string]string{"error": "no encontrado"})
        return
    }
    defer reader.Close()
    c.streaming.Pipe(ctx, reader, "video/mp4")
}
```

### 4. Servir bytes generados dinámicamente

```go
func (c *QRController) Generate(ctx *nexgou.Context) {
    url := ctx.Request.URL.Query().Get("url")
    pngBytes := generateQRCode(url)
    c.streaming.ServeBytes(ctx, pngBytes, "image/png")
}
```

### 5. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.LogModule,
        nexgou.StreamingModule,
    },
    Providers: []any{NewFileController, NewMediaController},
})
```
