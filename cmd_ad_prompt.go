package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
)

// splitADArgs separates flags from positional names so flags may appear
// before or after the names. boolFlags lists flags that take no value; any
// other flag written without "=" consumes the next argument as its value.
// An argument that is exactly "--" ends flag processing.
func splitADArgs(args []string, boolFlags map[string]bool) (flags, positionals []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' {
			positionals = append(positionals, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") || boolFlags[name] {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positionals
}

// parseADArgs parses the flags in args into fs and returns the positional
// names. fs must have been created with flag.ContinueOnError.
func parseADArgs(fs *flag.FlagSet, args []string, boolFlags map[string]bool) ([]string, error) {
	fs.SetOutput(io.Discard)
	flags, positionals := splitADArgs(args, boolFlags)
	if err := fs.Parse(flags); err != nil {
		return nil, err
	}
	return positionals, nil
}

// promptLine writes "label: " to out and returns the trimmed line read from
// in. It returns an error on EOF before any input.
func promptLine(in io.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprintf(out, "%s: ", label)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// confirmByName asks the user to type name to confirm; returns true only
// on an exact match.
func confirmByName(in io.Reader, out io.Writer, action, name string) bool {
	fmt.Fprintf(out, "To %s, type its name (%s) to confirm: ", action, name)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return false
	}
	return strings.TrimRight(line, "\r\n") == name
}

// confirmADDestructive gates delete/disable operations: --yes skips the
// prompt, a non-terminal stdin without --yes is refused, and otherwise the
// user must type the object name.
func confirmADDestructive(yes bool, action, name string) error {
	if yes {
		return nil
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		return fmt.Errorf("refusing to %s without confirmation: stdin is not a terminal (pass --yes to proceed)", action)
	}
	if !confirmByName(os.Stdin, os.Stderr, action, name) {
		return errors.New("aborted")
	}
	return nil
}

// readPasswordLine reads one line from in and strips only the line ending,
// so passwords may contain leading or trailing spaces.
func readPasswordLine(in io.Reader) (string, error) {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return "", errors.New("no password received on stdin")
	}
	pw := strings.TrimRight(line, "\r\n")
	if pw == "" {
		return "", errors.New("password must not be empty")
	}
	return pw, nil
}

// readNewPassword returns a password from stdin: one line when fromStdin is
// true; otherwise two no-echo prompts (on stderr) that must match.
func readNewPassword(fromStdin bool) (string, error) {
	if fromStdin {
		return readPasswordLine(os.Stdin)
	}
	fd := os.Stdin.Fd()
	if !term.IsTerminal(fd) {
		return "", errors.New("stdin is not a terminal: pass --password-stdin to read the password from stdin")
	}
	fmt.Fprint(os.Stderr, "New password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", errors.New("failed to read password")
	}
	fmt.Fprint(os.Stderr, "Confirm password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", errors.New("failed to read password")
	}
	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}
	if len(first) == 0 {
		return "", errors.New("password must not be empty")
	}
	return string(first), nil
}
