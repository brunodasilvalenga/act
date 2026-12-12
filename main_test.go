package main

import (
	"bytes"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestParseGlobalFlags(t *testing.T) {
	tests := []struct {
		name            string
		args            []string
		wantRemaining   []string
		wantProfile     string
		wantRegion      string
		wantEnv         string
		wantShowVersion bool
	}{
		{
			name:          "no flags",
			args:          []string{"ec2"},
			wantRemaining: []string{"ec2"},
		},
		{
			name:          "profile flag",
			args:          []string{"--profile", "prod", "ec2"},
			wantRemaining: []string{"ec2"},
			wantProfile:   "prod",
		},
		{
			name:          "region flag",
			args:          []string{"--region", "us-west-2", "ec2"},
			wantRemaining: []string{"ec2"},
			wantRegion:    "us-west-2",
		},
		{
			name:          "env flag",
			args:          []string{"--env", "staging", "ec2"},
			wantRemaining: []string{"ec2"},
			wantEnv:       "staging",
		},
		{
			name:            "version flag",
			args:            []string{"--version"},
			wantRemaining:   nil,
			wantShowVersion: true,
		},
		{
			name:          "single-dash variants",
			args:          []string{"-profile", "prod", "-region", "us-east-1", "ec2"},
			wantRemaining: []string{"ec2"},
			wantProfile:   "prod",
			wantRegion:    "us-east-1",
		},
		{
			name:          "flag with no following value is dropped silently",
			args:          []string{"ec2", "--profile"},
			wantRemaining: []string{"ec2"},
		},
		{
			name:          "flags interspersed with subcommand args",
			args:          []string{"ec2", "--tag", "Name=x", "--profile", "prod"},
			wantRemaining: []string{"ec2", "--tag", "Name=x"},
			wantProfile:   "prod",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var profile, region, env string
			var showVersion bool
			remaining := parseGlobalFlags(tt.args, &profile, &region, &env, &showVersion)

			if !reflect.DeepEqual(remaining, tt.wantRemaining) {
				t.Errorf("remaining = %v, want %v", remaining, tt.wantRemaining)
			}
			if profile != tt.wantProfile {
				t.Errorf("profile = %q, want %q", profile, tt.wantProfile)
			}
			if region != tt.wantRegion {
				t.Errorf("region = %q, want %q", region, tt.wantRegion)
			}
			if env != tt.wantEnv {
				t.Errorf("env = %q, want %q", env, tt.wantEnv)
			}
			if showVersion != tt.wantShowVersion {
				t.Errorf("showVersion = %v, want %v", showVersion, tt.wantShowVersion)
			}
		})
	}
}

func TestHasHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"empty args", []string{}, false},
		{"help keyword", []string{"help"}, true},
		{"double-dash help", []string{"--help"}, true},
		{"short help flag", []string{"-h"}, true},
		{"not help", []string{"ec2"}, false},
		{"help not in first position", []string{"ec2", "help"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasHelp(tt.args); got != tt.want {
				t.Errorf("hasHelp(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestSubcommandNeedsAWSCLI(t *testing.T) {
	tests := []struct {
		name    string
		subcmd  string
		subArgs []string
		want    bool
	}{
		{"doctor does not need aws cli", "doctor", nil, false},
		{"env does not need aws cli", "env", nil, false},
		{"env list does not need aws cli", "env", []string{"list"}, false},
		{"init does not need aws cli", "init", nil, false},
		{"bare fav needs aws cli (picker + StartSession)", "fav", nil, true},
		{"fav list does not need aws cli", "fav", []string{"list"}, false},
		{"fav add does not need aws cli", "fav", []string{"add", "i-0123456789abcdef0"}, false},
		{"fav rm does not need aws cli", "fav", []string{"rm", "i-0123456789abcdef0"}, false},
		{"fav with unknown subcommand needs aws cli", "fav", []string{"bogus"}, true},
		{"ad needs aws cli", "ad", nil, true},
		{"ec2 needs aws cli", "ec2", nil, true},
		{"forward needs aws cli", "forward", nil, true},
		{"ecs needs aws cli", "ecs", nil, true},
		{"ssm needs aws cli", "ssm", nil, true},
		{"rds needs aws cli", "rds", nil, true},
		{"upgrade needs aws cli (unchanged behavior)", "upgrade", nil, true},
		{"empty subcmd needs aws cli (unchanged behavior)", "", nil, true},
		{"unknown subcmd needs aws cli (unchanged behavior)", "bogus", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := subcommandNeedsAWSCLI(tt.subcmd, tt.subArgs); got != tt.want {
				t.Errorf("subcommandNeedsAWSCLI(%q, %v) = %v, want %v", tt.subcmd, tt.subArgs, got, tt.want)
			}
		})
	}
}

func TestParseTags(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantRemaining []string
		wantTags      []string
	}{
		{
			name:          "no tags",
			args:          []string{"--local-port", "5432"},
			wantRemaining: []string{"--local-port", "5432"},
		},
		{
			name:          "single tag",
			args:          []string{"--tag", "Environment=prod"},
			wantRemaining: nil,
			wantTags:      []string{"Environment=prod"},
		},
		{
			name:          "multiple tags interspersed",
			args:          []string{"--tag", "Environment=prod", "--local-port", "5432", "--tag", "Team=platform"},
			wantRemaining: []string{"--local-port", "5432"},
			wantTags:      []string{"Environment=prod", "Team=platform"},
		},
		{
			name:          "single-dash tag flag",
			args:          []string{"-tag", "Name=bastion"},
			wantRemaining: nil,
			wantTags:      []string{"Name=bastion"},
		},
		{
			name:          "tag with no following value is dropped silently",
			args:          []string{"--tag"},
			wantRemaining: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remaining, tags := parseTags(tt.args)
			if !reflect.DeepEqual(remaining, tt.wantRemaining) {
				t.Errorf("remaining = %v, want %v", remaining, tt.wantRemaining)
			}
			if !reflect.DeepEqual(tags, tt.wantTags) {
				t.Errorf("tags = %v, want %v", tags, tt.wantTags)
			}
		})
	}
}

func TestParseDirectory(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantRemaining []string
		wantDirectory string
	}{
		{
			name:          "no flag",
			args:          []string{"user", "list"},
			wantRemaining: []string{"user", "list"},
		},
		{
			name:          "flag at start",
			args:          []string{"--directory", "d-1234567890", "user", "list"},
			wantRemaining: []string{"user", "list"},
			wantDirectory: "d-1234567890",
		},
		{
			name:          "flag in middle",
			args:          []string{"user", "--directory", "d-1234567890", "list"},
			wantRemaining: []string{"user", "list"},
			wantDirectory: "d-1234567890",
		},
		{
			name:          "flag at end",
			args:          []string{"user", "list", "--directory", "d-1234567890"},
			wantRemaining: []string{"user", "list"},
			wantDirectory: "d-1234567890",
		},
		{
			name:          "single-dash flag",
			args:          []string{"-directory", "d-1234567890"},
			wantRemaining: nil,
			wantDirectory: "d-1234567890",
		},
		{
			name:          "last flag wins",
			args:          []string{"--directory", "d-1111111111", "--directory", "d-2222222222"},
			wantRemaining: nil,
			wantDirectory: "d-2222222222",
		},
		{
			name:          "flag with no following value is dropped silently",
			args:          []string{"user", "--directory"},
			wantRemaining: []string{"user"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remaining, directory := parseDirectory(tt.args)
			if !reflect.DeepEqual(remaining, tt.wantRemaining) {
				t.Errorf("remaining = %v, want %v", remaining, tt.wantRemaining)
			}
			if directory != tt.wantDirectory {
				t.Errorf("directory = %q, want %q", directory, tt.wantDirectory)
			}
		})
	}
}

func TestDoctorRejectsUnknownFlags(t *testing.T) {
	bin := buildTestBinary(t)

	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantStderr string
	}{
		{
			name:       "unknown flag is rejected",
			args:       []string{"doctor", "--totally-bogus-flag"},
			wantExit:   2,
			wantStderr: "flag provided but not defined: -totally-bogus-flag",
		},
		{
			name:       "misspelled --fix is rejected",
			args:       []string{"doctor", "--fixx"},
			wantExit:   2,
			wantStderr: "flag provided but not defined: -fixx",
		},
		{
			name:       "skip-confirm without fix still errors with exit 1",
			args:       []string{"doctor", "--skip-confirm"},
			wantExit:   1,
			wantStderr: "Error: --skip-confirm has no effect without --fix",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(bin, tt.args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err := cmd.Run()

			exitCode := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("failed to run binary: %v", err)
			}

			if exitCode != tt.wantExit {
				t.Errorf("exit code = %d, want %d (stderr: %s)", exitCode, tt.wantExit, stderr.String())
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func buildTestBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "act_test_bin")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build test binary: %v\n%s", err, out)
	}
	return bin
}

func captureStderr(f func()) string {
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	f()

	w.Close()
	os.Stderr = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestHelpFunctionsContainDocumentedFlags(t *testing.T) {
	tests := []struct {
		name         string
		fn           func()
		wantContains []string
	}{
		{"printUsage", printUsage, []string{"ec2", "forward", "ecs", "rds", "ad", "fav", "init", "doctor", "upgrade", "--profile", "--region", "--env", "--version"}},
		{"printEC2Help", printEC2Help, []string{"ssh", "rdp", "cp", "--tag"}},
		{"printForwardHelp", printForwardHelp, []string{"--local-port", "--remote-port", "--target", "--remote-host", "--tag"}},
		{"printECSHelp", printECSHelp, []string{"logs", "--cluster", "--service"}},
		{"printRDSHelp", printRDSHelp, []string{"--local-port", "--bastion", "--no-bastion", "--tag"}},
		{"printADHelp", printADHelp, []string{"select", "user", "group", "list", "show", "groups", "members", "--directory",
			"create", "reset-password", "disable", "delete", "add-member", "remove-member",
			"--given-name", "--surname", "--email", "--no-password", "--password-stdin", "--scope", "--type", "--yes"}},
		{"printECSLogsHelp", printECSLogsHelp, []string{"--cluster", "--service", "--log-group", "--since", "--no-follow"}},
		{"printEC2SSHHelp", printEC2SSHHelp, []string{"--target", "--user", "--tag", "--push-key", "--push-key-path"}},
		{"printFavHelp", printFavHelp, []string{"add", "rm"}},
		{"printDoctorHelp", printDoctorHelp, []string{"--profile", "--region"}},
		{"printInitHelp", printInitHelp, []string{"~/.act.json"}},
		{"printEC2RDPHelp", printEC2RDPHelp, []string{"--target", "--local-port", "--key", "--no-open", "--tag"}},
		{"printEC2CPHelp", printEC2CPHelp, []string{"--target", "--user", "--download", "--recursive", "--tag"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureStderr(tt.fn)
			for _, want := range tt.wantContains {
				if !strings.Contains(output, want) {
					t.Errorf("%s output missing expected substring %q\nfull output:\n%s", tt.name, want, output)
				}
			}
		})
	}
}

func TestSplitADArgs(t *testing.T) {
	bools := map[string]bool{"yes": true}
	tests := []struct {
		name      string
		args      []string
		wantFlags []string
		wantPos   []string
	}{
		{"flags before names", []string{"--surname", "Doe", "jdoe"}, []string{"--surname", "Doe"}, []string{"jdoe"}},
		{"flags after names", []string{"jdoe", "--surname", "Doe"}, []string{"--surname", "Doe"}, []string{"jdoe"}},
		{"interleaved", []string{"g", "--scope", "Global", "m", "--yes"}, []string{"--scope", "Global", "--yes"}, []string{"g", "m"}},
		{"bool flag takes no value", []string{"--yes", "jdoe"}, []string{"--yes"}, []string{"jdoe"}},
		{"equals form", []string{"--surname=Doe", "jdoe"}, []string{"--surname=Doe"}, []string{"jdoe"}},
		{"terminator", []string{"--yes", "--", "--weird", "-x"}, []string{"--yes"}, []string{"--weird", "-x"}},
		{"lone dash is positional", []string{"-"}, nil, []string{"-"}},
		{"trailing value flag", []string{"jdoe", "--surname"}, []string{"--surname"}, []string{"jdoe"}},
		{"empty", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags, pos := splitADArgs(tt.args, bools)
			if !reflect.DeepEqual(flags, tt.wantFlags) || !reflect.DeepEqual(pos, tt.wantPos) {
				t.Errorf("splitADArgs(%q) = %q, %q; want %q, %q", tt.args, flags, pos, tt.wantFlags, tt.wantPos)
			}
		})
	}
}

func TestParseADArgs(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "")
	surname := fs.String("surname", "", "")
	pos, err := parseADArgs(fs, []string{"jdoe", "--yes", "--surname", "Doe"}, map[string]bool{"yes": true})
	if err != nil || !*yes || *surname != "Doe" || !reflect.DeepEqual(pos, []string{"jdoe"}) {
		t.Errorf("got pos=%q yes=%v surname=%q err=%v", pos, *yes, *surname, err)
	}
	if _, err := parseADArgs(flag.NewFlagSet("t", flag.ContinueOnError), []string{"--bogus"}, nil); err == nil {
		t.Error("expected error for unknown flag")
	}
}

func TestConfirmByName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"exact", "jdoe\n", true},
		{"exact crlf", "jdoe\r\n", true},
		{"exact no newline", "jdoe", true},
		{"mismatch", "jdoe2\n", false},
		{"case differs", "JDOE\n", false},
		{"empty line", "\n", false},
		{"eof", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if got := confirmByName(strings.NewReader(tt.input), &out, "delete user", "jdoe"); got != tt.want {
				t.Errorf("confirmByName(%q) = %v, want %v", tt.input, got, tt.want)
			}
			if !strings.Contains(out.String(), "jdoe") {
				t.Errorf("prompt = %q, want it to name the object", out.String())
			}
		})
	}
}

func TestPromptLine(t *testing.T) {
	var out bytes.Buffer
	got, err := promptLine(strings.NewReader("  Jane \n"), &out, "Given name")
	if err != nil || got != "Jane" {
		t.Errorf("promptLine = %q, %v; want Jane, nil", got, err)
	}
	if out.String() != "Given name: " {
		t.Errorf("prompt = %q", out.String())
	}
	if _, err := promptLine(strings.NewReader(""), &out, "x"); err == nil {
		t.Error("expected error on EOF")
	}
	if got, err := promptLine(strings.NewReader("last"), &out, "x"); err != nil || got != "last" {
		t.Errorf("promptLine without newline = %q, %v", got, err)
	}
}

func TestReadPasswordLine(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"line", "dummy-pass\n", "dummy-pass", false},
		{"crlf", "dummy-pass\r\n", "dummy-pass", false},
		{"keeps spaces", " a b \n", " a b ", false},
		{"no newline", "dummy-pass", "dummy-pass", false},
		{"empty line", "\n", "", true},
		{"eof", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readPasswordLine(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("readPasswordLine(%q) = %q, %v", tt.input, got, err)
			}
		})
	}
}
