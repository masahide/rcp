package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rcp.yaml")
	if err := os.WriteFile(path, []byte("dummyInput: 1K\ndummyOutput: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, env, flag, want string
	}{
		{"config", "", "", "1,024 / 1,024 bytes"},
		{"environment", "2K", "", "2,048 / 2,048 bytes"},
		{"flag", "2K", "3K", "3,072 / 3,072 bytes"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("RCP_DUMMYINPUT", test.env)
			cmd := newRootCommand()
			var output bytes.Buffer
			cmd.SetOut(&output)
			args := []string{"send", "-s", "--config", path}
			if test.flag != "" {
				args = append(args, "--dummyInput", test.flag)
			}
			cmd.SetArgs(args)
			if err := cmd.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), test.want) {
				t.Fatalf("output = %q, want %q", output.String(), test.want)
			}
		})
	}
}

func TestSendReturnsTransferErrors(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "rcp.yaml")
	if err := os.WriteFile(config, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RCP_DUMMYINPUT", "")
	cmd := newRootCommand()
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"send", "-s", "--config", config, "--input", filepath.Join(dir, "missing"), "--dummyOutput"})
	if err := cmd.ExecuteContext(t.Context()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("send = %v, want open input error", err)
	}
}
