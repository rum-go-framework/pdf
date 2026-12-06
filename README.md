# pdf

`pdf` generates PDFs from Typst templates through an HTTP service. Use it
for reports, invoices, or other documents rendered by a Typst endpoint.

For local, in-process rendering or editing existing PDFs, use a different
tool.

## Install

Install the Go module with the following command.

```sh
go get github.com/rum-go-framework/pdf
```

Install the external `typst` executable on the server and put it on the
`PATH` of the process that handles compilation. Your Go application needs
the full URL of the generation endpoint, including any route prefix.

## Usage

This program generates a receipt using an unauthenticated endpoint.
Replace `http://localhost:8085/` with your generation endpoint. For a
JWT-enabled endpoint, use `pdf.NewJwtAuth` with your token.

```go
package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"time"

	"github.com/rum-go-framework/pdf"
)

func main() {
	client, err := pdf.New("http://localhost:8085/")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const template = "= Receipt 1042\nPayment received: USD 49.00.\n"
	var output bytes.Buffer
	info, err := client.GeneratePDFFromString(
		ctx, &output, "", template, nil, nil,
	)
	if err != nil {
		log.Fatalf(
			"generate receipt (%s): %v\n%s",
			info.CorrelationID, err, info.Stderr,
		)
	}

	if err := os.WriteFile(
		"receipt.pdf", output.Bytes(), 0644,
	); err != nil {
		log.Fatal(err)
	}
}
```

For a file-based example, see [the example module](./example).

## API

### New

Use the supplied HTTP or HTTPS endpoint without sending an `Authorization`
header.

```go
func New(faasGateway string, opts ...Option) (*Client, error)
```

### NewJwtAuth

Use a nonempty JWT to set the `Authorization` header to the supplied string
verbatim.

```go
func NewJwtAuth(authKey, faasGateway string, opts ...Option) (*Client, error)
```

### WithTimeout

Set the HTTP client's timeout. It defaults to 120 seconds, and zero disables it.

```go
func WithTimeout(timeout time.Duration) Option
```

### WithHTTPClient

Replace the default HTTP client with the supplied non-nil client and its
settings.

```go
func WithHTTPClient(client *http.Client) Option
```

### WithInsecureSkipVerify

Disable TLS certificate and hostname verification.

```go
func WithInsecureSkipVerify() Option
```

This option requires an `*http.Transport`. If the client's transport is nil,
it uses the default transport as the starting point.

### Convert

Compile a template supplied as bytes and write the decoded PDF to `w`.

```go
func (c *Client) Convert(
	ctx context.Context,
	w io.Writer,
	content string,
	templateData []byte,
	options []string,
	media []MediaFile,
) (ResponseInfo, error)
```

### GeneratePDFFromFile

Read a local template file and write the PDF to `w`.

```go
func (c *Client) GeneratePDFFromFile(
	ctx context.Context,
	w io.Writer,
	content, templateFilePath string,
	options []string,
	media []MediaFile,
) (ResponseInfo, error)
```

### GeneratePDFFromString

Compile Typst source supplied as a string and write the PDF to `w`.

```go
func (c *Client) GeneratePDFFromString(
	ctx context.Context,
	w io.Writer,
	content, templateString string,
	options []string,
	media []MediaFile,
) (ResponseInfo, error)
```

### SavePDF

Read a local template and create or truncate the local output file.

```go
func (c *Client) SavePDF(
	ctx context.Context,
	content, templateFilePath, outputPath string,
	options []string,
	media []MediaFile,
) (ResponseInfo, error)
```

`SavePDF` closes the file and attempts to remove it if conversion or
closing fails.

### Template content

The client sends `content` verbatim as a separate request field. Pass `""`
for a self-contained template.

### Compiler options

A nil or empty `options` slice sends the following flags. A nonempty
slice replaces these defaults.

- `--ignore-system-fonts`
- `--font-path=fonts`
- `--diagnostic-format=short`

### Media files

Supply assets as `MediaFile{Name: name, Data: data}`. Set `Name` to the path
the template or compiler expects. For example, a font under the default font
path can use `fonts/Lato-Regular.ttf`.

Later entries with the same name replace earlier ones.

### Response metadata

Each generation method returns `(ResponseInfo, error)`. Check the returned
metadata on errors too. `ResponseInfo` contains these fields.

- `CorrelationID`
- `Stdout`
- `Stderr`

Use `WithCorrelationID(ctx, id)` to set the request ID and
`CorrelationIDFromContext(ctx)` to read it. The client generates a UUID
if none is set.

The response's `X-Correlation-ID` takes precedence when present, followed
by `X-Request-ID`.

## Errors

### Endpoint and JWT validation

Use `errors.Is` with `pdf.ErrInvalidGateway` for an empty endpoint and
`pdf.ErrInvalidAuth` for an empty JWT.

Supply a full endpoint URL with an `http` or `https` scheme and a host.
Construction returns a `*url.Error` if the URL cannot be parsed, or a
`*pdf.ConnectionError` if a parsed URL fails the scheme or host check.
Some other invalid URLs only fail on the first request.

### HTTP errors

Use `errors.As` for `*pdf.HTTPError` on any status other than `200 OK`.
It matches `pdf.ErrConnection` and carries these fields.

- `StatusCode`
- `Status`
- `Body`
- `CorrelationID`

### Generation errors

Use `errors.Is(err, pdf.ErrNotGenerated)` when the service reports a
generation failure or omits PDF data from a successful HTTP response.
Use `errors.As` for `*pdf.NotGeneratedError` to inspect `Message` and
`CorrelationID`.

### Connection errors

Use `errors.As` for `*pdf.ConnectionError`. It covers unsupported URL
schemes, request failures, response reads, and malformed JSON in a
`200 OK` response.

For this error, `errors.Is(err, pdf.ErrConnection)` always matches.
`errors.Is` can also match a wrapped cause such as
`context.DeadlineExceeded` or `context.Canceled`.

### File, decoding, and write errors

Check errors from local file operations, base64 decoding, and output writes.
Missing templates produce a descriptive error that wraps `os.ErrNotExist`.

## Concurrency and lifecycle

Reuse a configured client across goroutines. For concurrent requests:

- Keep shared inputs read-only.
- Use separate or synchronized writers.
- Call `SavePDF` with distinct output paths.

The client closes HTTP response bodies itself and has no `Close` method.
You close any writer you provide.

Context cancellation applies to the HTTP exchange. The client buffers
and decodes the response before writing the PDF.

## Anti-patterns

### Assuming custom flags extend the defaults

To add a flag while keeping the default font and diagnostic behavior,
pass the three default flags along with the new flag.

### Applying WithTimeout before WithHTTPClient

Options run in order, so apply `WithHTTPClient` first. Later options can
mutate the supplied client. Finish configuration before sharing it.

### Saving directly over a PDF you need to keep

`SavePDF` truncates an existing destination before contacting the service.
Generate to a temporary file in the same directory and rename it into
place after success.

## Testing

The [Typst fixtures](./test/typst) include templates and supporting assets.
The fixture loaders are private test helpers.

The service-backed tests skip unless both `PDF_GENERATOR_ENDPOINT` and
`PDF_GENERATOR_AUTH_KEY` are set for a JWT-enabled service.

For application tests without Typst, point the client at an
`httptest.Server` that returns the service response shape, such as HTTP 200
with a JSON `pdf` field containing base64-encoded PDF bytes.
