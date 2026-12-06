package logger

import (
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestLogOutput(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}

	originalStderr, originalDebug := os.Stderr, debugLogs
	t.Cleanup(func() {
		os.Stderr, debugLogs = originalStderr, originalDebug
		file.Close()
	})
	os.Stderr = file

	debugLogs = false
	Debug("This line must be suppressed")
	Info("Service %s started", "example")
	Warn("Retry %d", 2)
	Error("Request failed")
	Success("Payment %s received", "123")

	debugLogs = true
	Debug("Checking payment status")

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"[INFO] Service example started",
		"[WARN] Retry 2",
		"[ERROR] Request failed",
		"[SUCCESS] Payment 123 received",
		"[DEBUG] Checking payment status",
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) != len(want)+1 || lines[len(lines)-1] != "" {
		t.Fatalf("expected %d newline-terminated lines, got %q", len(want), output)
	}

	timestamp := regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z\] `)
	for i, message := range want {
		prefix := timestamp.FindString(lines[i])
		if prefix == "" || strings.TrimPrefix(lines[i], prefix) != message {
			t.Errorf("line %d = %q, want UTC timestamp followed by %q", i+1, lines[i], message)
		}
	}
}

func TestDebugEnabled(t *testing.T) {
	if expected := os.Getenv("GO_LOGGER_TEST_EXPECT_DEBUG"); expected != "" {
		if want := expected == "true"; DebugEnabled() != want {
			t.Fatalf("DebugEnabled() = %t, want %t", DebugEnabled(), want)
		}
		return
	}

	// Keep a call in the parent process so coverage includes this function.
	if DebugEnabled() != debugLogs {
		t.Fatal("DebugEnabled() disagrees with the active setting")
	}

	for _, tc := range []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty", value: "", want: "false"},
		{name: "disabled", value: "false", want: "false"},
		{name: "enabled", value: "true", want: "true"},
		{name: "case sensitive", value: "TRUE", want: "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestDebugEnabled$")
			cmd.Env = append(os.Environ(),
				"DEBUG_LOGS="+tc.value,
				"GO_LOGGER_TEST_EXPECT_DEBUG="+tc.want,
			)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("logger subprocess: %v\n%s", err, output)
			}
		})
	}
}
