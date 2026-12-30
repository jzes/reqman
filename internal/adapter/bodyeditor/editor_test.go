package bodyeditor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jzes/reqman/internal/config"
)

func writeScript(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+content), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEditorRoundTrip(t *testing.T) {
	for _, mode := range []config.EditorMode{config.InLine, config.GUI, config.SidePanelTmux, config.SidePanelHerdr} {
		t.Run(string(mode), func(t *testing.T) {
			dir := t.TempDir()
			editor := writeScript(t, dir, "my editor", `test "$1" = '--wait' || exit 2
test "$(cat "$2")" = '{"old":true}' || exit 3
printf '{"edited":true}' > "$2"
`)
			log := filepath.Join(dir, "commands")
			t.Setenv("COMMAND_LOG", log)
			writeScript(t, dir, "tmux", `printf '%s\n' "$*" >> "$COMMAND_LOG"
if [ "$1" = split-window ]; then
  test "$2" = '-h' || exit 4
  sh -c "$6" || exit 5
  printf '%%42\n'
fi
`)
			writeScript(t, dir, "herdr", `printf '%s\n' "$*" >> "$COMMAND_LOG"
case "$2" in
  split) printf '{"result":{"pane":{"pane_id":"w1:p42"}}}' ;;
  run) sh -c "$4" ;;
esac
`)
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			session, err := New(context.Background(), mode, quote(editor)+" --wait", "../my request.curl", `{"old":true}`)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Base(session.Path) != "my request.json" {
				t.Fatal(session.Path)
			}
			info, err := os.Stat(session.Path)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatalf("file permissions: %v, %v", info, err)
			}
			if err := session.Run(); err != nil {
				t.Fatal(err)
			}
			if session.Body != `{"edited":true}` {
				t.Fatal(session.Body)
			}
			if _, err := os.Stat(session.dir); !os.IsNotExist(err) {
				t.Fatal("temporary directory not removed")
			}
			if mode == config.SidePanelHerdr {
				data, _ := os.ReadFile(log)
				if !strings.Contains(string(data), "--direction right --focus") || !strings.Contains(string(data), "close w1:p42") {
					t.Fatal(string(data))
				}
			}
		})
	}
}

func TestEditorFailuresAndEmptyBody(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		wantErr      bool
	}{
		{"non-JSON body", `printf 'plain text' > "$1"`, false},
		{"editor failure", "exit 9", true},
		{"deleted file", `rm "$1"`, true},
		{"empty body", `printf '' > "$1"`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			editor := writeScript(t, t.TempDir(), "editor", tc.script)
			s, err := New(context.Background(), config.GUI, quote(editor), "test.curl", `{}`)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Run(); (err != nil) != tc.wantErr {
				t.Fatalf("Run() = %v", err)
			}
			if tc.name == "non-JSON body" && s.Body != "plain text" {
				t.Fatalf("non-JSON edits not imported: %q", s.Body)
			}
			if _, err := os.Stat(s.dir); !os.IsNotExist(err) {
				t.Fatal("temporary files leaked")
			}
		})
	}
	for _, editor := range []string{"", "'", "$(echo editor)"} {
		if _, err := New(context.Background(), config.GUI, editor, "test", ""); err == nil {
			t.Errorf("accepted EDITOR %q", editor)
		}
	}
}

func TestBodyBufferExtensionAndContent(t *testing.T) {
	for _, tc := range []struct {
		name, body, extension string
	}{
		{"JSON", `{"ok":true}`, ".json"},
		{"text", "plain text\n", ".txt"},
		{"empty", "", ".txt"},
		{"invalid JSON", `{"unfinished":`, ".txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(context.Background(), config.GUI, "true", "request.curl", tc.body)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Ext(s.Path) != tc.extension {
				t.Fatalf("buffer path = %q, want extension %s", s.Path, tc.extension)
			}
			if err := s.Run(); err != nil {
				t.Fatal(err)
			}
			if s.Body != tc.body {
				t.Fatalf("body = %q, want %q", s.Body, tc.body)
			}
		})
	}
}

func TestDisposableBuffer(t *testing.T) {
	for _, mode := range []config.EditorMode{config.InLine, config.GUI, config.SidePanelTmux, config.SidePanelHerdr} {
		for _, action := range []string{"edit", "delete", "fail", "empty"} {
			t.Run(string(mode)+"/"+action, func(t *testing.T) {
				dir := t.TempDir()
				body := "plain text\nnot JSON\n"
				if action == "empty" {
					body = ""
				}
				t.Setenv("EXPECTED_BODY", body)
				script := `test "$1" = '--wait' || exit 2
printf '%s' "$EXPECTED_BODY" | cmp - "$2" || exit 3
`
				switch action {
				case "delete":
					script += `rm "$2"`
				case "fail":
					script += "exit 9"
				default:
					script += `printf 'changed; still not JSON' > "$2"`
				}
				editor := writeScript(t, dir, "my editor", script)
				writeScript(t, dir, "tmux", `if [ "$1" = split-window ]; then
sh -c "$6"
printf '%%42\n'
fi
`)
				writeScript(t, dir, "herdr", `case "$2" in
split) printf '{"result":{"pane":{"pane_id":"w1:p42"}}}' ;;
run) sh -c "$4" ;;
esac
`)
				t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
				session, err := NewBuffer(context.Background(), mode, quote(editor)+" --wait", "response", body)
				if err != nil {
					t.Fatal(err)
				}
				if filepath.Base(session.Path) != "response.txt" {
					t.Fatal(session.Path)
				}
				info, err := os.Stat(session.Path)
				if err != nil || info.Mode().Perm() != 0600 {
					t.Fatalf("buffer permissions: %v, %v", info, err)
				}
				if err := session.Run(); (err != nil) != (action == "fail") {
					t.Fatalf("Run() = %v", err)
				}
				if session.Body != "" {
					t.Fatal("buffer edits were imported")
				}
				if _, err := os.Stat(session.dir); !os.IsNotExist(err) {
					t.Fatal("temporary buffer leaked")
				}
			})
		}
	}
}

func TestDisposableBufferMissingEditor(t *testing.T) {
	for _, editor := range []string{"", " \t\n"} {
		_, err := NewBuffer(context.Background(), config.InLine, editor, "response", "text")
		if err == nil || !strings.Contains(err.Error(), "EDITOR is empty") {
			t.Fatalf("NewBuffer() error = %v", err)
		}
	}
}

func TestPaneWaitCanBeCanceled(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "tmux", "printf '%%42\\n'\n")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	s, err := New(ctx, config.SidePanelTmux, "vi", "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Run(); err == nil {
		t.Fatal("expected cancellation")
	}
	if _, err := os.Stat(s.dir); !os.IsNotExist(err) {
		t.Fatal("temporary files leaked")
	}
}

func TestManuallyClosedPane(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "tmux", "if [ \"$1\" = split-window ]; then printf '%%42\\n'; else exit 1; fi\n")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s, err := New(ctx, config.SidePanelTmux, "vi", "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Run(); err == nil || !strings.Contains(err.Error(), "pane closed") {
		t.Fatalf("Run() = %v", err)
	}
	if _, err := os.Stat(s.dir); !os.IsNotExist(err) {
		t.Fatal("temporary files leaked")
	}
}
