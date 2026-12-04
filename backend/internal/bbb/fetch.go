package bbb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultURL is the Big Blue Bulletin page.
const DefaultURL = "https://www.pingry.org/experience/community-life/bbb"

// maxBodyBytes bounds a fetch; the page is about 134 KB.
const (
	maxBodyBytes   = 8 << 20
	maxStderrBytes = 4 << 10
)

// defaultCommandTimeout bounds a shell-command fetch when CommandTimeout is unset.
const defaultCommandTimeout = 2 * time.Minute

// Fetcher downloads the page over HTTP, or runs Command via `sh -c` when set.
type Fetcher struct {
	Client         *http.Client
	URL            string
	UserAgent      string
	Command        string
	CommandTimeout time.Duration
}

// NewFetcher returns a Fetcher with a 20 s HTTP timeout.
func NewFetcher(url, userAgent string) *Fetcher {
	return &Fetcher{
		Client:    &http.Client{Timeout: 20 * time.Second},
		URL:       url,
		UserAgent: userAgent,
	}
}

// Fetched is one download of the page.
type Fetched struct {
	Status int
	Body   []byte
	Hash   string // hex sha256 of Body
}

// StatusError is returned for a non-200 response.
type StatusError struct{ Status int }

func (e *StatusError) Error() string { return fmt.Sprintf("bbb fetch: HTTP %d", e.Status) }

// Fetch downloads the page. When Command is non-empty, it runs the command via
// `sh -c` and reads the page from stdout; otherwise it fetches URL over HTTP
// (where a non-200 response returns the status in Fetched along with a
// *StatusError).
func (f *Fetcher) Fetch(ctx context.Context) (Fetched, error) {
	if f.Command != "" {
		return f.fetchCommand(ctx)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return Fetched{}, fmt.Errorf("bbb fetch: %w", err)
	}
	req.Header.Set("User-Agent", f.UserAgent)
	req.Header.Set("Accept", "text/html")

	resp, err := f.Client.Do(req)
	if err != nil {
		return Fetched{}, fmt.Errorf("bbb fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Fetched{Status: resp.StatusCode}, &StatusError{resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Fetched{Status: resp.StatusCode}, fmt.Errorf("bbb fetch: read body: %w", err)
	}
	return Fetched{Status: resp.StatusCode, Body: body, Hash: BodyHash(body)}, nil
}

func (f *Fetcher) fetchCommand(ctx context.Context) (Fetched, error) {
	timeout := f.CommandTimeout
	if timeout <= 0 {
		timeout = defaultCommandTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", f.Command) //nolint:gosec // G204: FETCH_CMD is operator-configured
	cmd.WaitDelay = 5 * time.Second
	if f.URL != "" {
		cmd.Env = append(os.Environ(), "BBB_URL="+f.URL)
	}

	stdout := &limitBuffer{limit: maxBodyBytes}
	stderr := &limitBuffer{limit: maxStderrBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.buf.String()); msg != "" {
			return Fetched{}, fmt.Errorf("bbb fetch command: %w: %s", err, msg)
		}
		return Fetched{}, fmt.Errorf("bbb fetch command: %w", err)
	}
	if stdout.overflow {
		return Fetched{}, fmt.Errorf("bbb fetch command: stdout exceeded %d bytes", maxBodyBytes)
	}
	body := stdout.buf.Bytes()
	if len(body) == 0 {
		return Fetched{}, errors.New("bbb fetch command: empty stdout")
	}
	return Fetched{Body: body, Hash: BodyHash(body)}, nil
}

type limitBuffer struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (b *limitBuffer) Write(p []byte) (int, error) {
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.overflow = true
		return len(p), nil
	}
	if len(p) > rem {
		b.overflow = true
		_, _ = b.buf.Write(p[:rem])
		return len(p), nil
	}
	return b.buf.Write(p)
}

// BodyHash is the hex sha256 of a raw page body.
func BodyHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
