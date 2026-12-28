package slides

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timefactoryio/fx"
	"github.com/timefactoryio/fx/zero"
)

func TestRegisterPublishesDeckAndRendersSource(t *testing.T) {
	const source = `slide deck & B`
	dir := filepath.Join(t.TempDir(), source)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	server := fx.NewFx("https://example.com")
	Register(server, dir)
	if _, ok := server.Output()[source]; !ok {
		t.Fatal("expected the deck to be published under its collection name")
	}

	frames := server.Frames()
	if len(frames) != 1 {
		t.Fatal("expected one registered frame")
	}
	if _, tagged := frames[0].Meta["tag"]; tagged {
		t.Fatal("expected the frame to be untagged")
	}
	html := string(frames[0].Data)
	if !strings.HasPrefix(html, `<div class="slides" data-source="slide deck &amp; B">`) {
		t.Fatal("expected the root to carry the escaped source")
	}
	script := strings.SplitN(html, "<script>", 2)
	if len(script) != 2 || strings.Contains(script[1], "slide deck") {
		t.Fatal("expected the script to stay independent of the source value")
	}
}

func TestRegisterLoadsSavedDeck(t *testing.T) {
	deck := zero.N{
		{Meta: map[string]string{"name": "slides"}},
		{Meta: map[string]string{"name": "cover", "type": "image/png"}, Data: []byte{0, 255}},
	}
	payload := deck.Encode()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/timefactory.fx")
		w.Write(payload)
	}))
	defer source.Close()

	server := fx.NewFx("https://example.com")
	Register(server, source.URL+"/remote-object")
	if got := server.Output()["slides"].Encode(); !bytes.Equal(got, payload) {
		t.Fatal("expected the decoded deck to be published under its collection name")
	}
	frames := server.Frames()
	if len(frames) != 1 || !bytes.HasPrefix(frames[0].Data, []byte(`<div class="slides" data-source="slides">`)) {
		t.Fatal("expected a slideshow frame pointing to the published deck")
	}
}

func TestRegisterExitsOnMissingDeck(t *testing.T) {
	const env = "FRAMES_TEST_MISSING_DECK"
	if dir := os.Getenv(env); dir != "" {
		Register(fx.NewFx("https://example.com"), dir)
		return
	}

	dir := filepath.Join(t.TempDir(), "missing-deck")
	_, statErr := os.Stat(dir)
	if !os.IsNotExist(statErr) {
		t.Fatalf("expected a missing path, got %v", statErr)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRegisterExitsOnMissingDeck$")
	cmd.Env = append(os.Environ(), env+"="+dir)
	output, err := cmd.Output()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 {
		t.Fatalf("expected exit status 1, got %v: %s", err, output)
	}
	if message := string(exit.Stderr); !strings.Contains(message, "input: stat ") ||
		!strings.Contains(message, statErr.Error()) {
		t.Fatalf("expected operation, source, and cause in stderr: %s", message)
	}
}
