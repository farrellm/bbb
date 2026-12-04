package bbb

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestFetchCommand(t *testing.T) {
	ctx := context.Background()

	t.Run("stdout and BBB_URL env", func(t *testing.T) {
		f := NewFetcher("https://example.org/bbb", "BBBWatch/test")
		f.Command = `printf '<html>%s</html>' "$BBB_URL"`

		got, err := f.Fetch(ctx)
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		want := "<html>https://example.org/bbb</html>"
		if string(got.Body) != want {
			t.Errorf("Body = %q, want %q", string(got.Body), want)
		}
		if got.Hash != BodyHash([]byte(want)) {
			t.Errorf("Hash = %q, want %q", got.Hash, BodyHash([]byte(want)))
		}
		if got.Status != 0 {
			t.Errorf("Status = %d, want 0", got.Status)
		}
	})

	t.Run("non-zero exit includes stderr", func(t *testing.T) {
		f := NewFetcher(DefaultURL, "BBBWatch/test")
		f.Command = `echo "upstream failed" >&2; exit 2`

		_, err := f.Fetch(ctx)
		if err == nil {
			t.Fatal("Fetch() succeeded, want error")
		}
		if !strings.Contains(err.Error(), "upstream failed") {
			t.Errorf("error = %q, want stderr included", err.Error())
		}
	})

	t.Run("empty stdout fails", func(t *testing.T) {
		f := NewFetcher(DefaultURL, "BBBWatch/test")
		f.Command = `true`

		_, err := f.Fetch(ctx)
		if err == nil || !strings.Contains(err.Error(), "empty stdout") {
			t.Errorf("Fetch() error = %v, want empty stdout error", err)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		f := NewFetcher(DefaultURL, "BBBWatch/test")
		f.Command = `sleep 5`
		f.CommandTimeout = 50 * time.Millisecond

		_, err := f.Fetch(ctx)
		if err == nil {
			t.Fatal("Fetch() succeeded, want timeout error")
		}
	})
}
