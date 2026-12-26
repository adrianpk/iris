package iris

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Every command the dispatchers accept has a catalog entry, so the help an
// agent reads always covers what the executable can do.
func TestHelpCatalogCoversDispatch(t *testing.T) {
	dispatched := dispatchedCommands(t, "app.go", "", "")
	dispatched = append(dispatched, dispatchedCommands(t, "project_cli.go", "func (app *App) runProjects(", "projects ")...)
	dispatched = append(dispatched, dispatchedCommands(t, "bridge_cli.go", "func (app *App) runBridge(", "bridge ")...)

	for _, name := range dispatched {
		if _, ok := findCommandDoc(name); !ok {
			t.Errorf("dispatched command %q has no help catalog entry", name)
		}
	}

	if len(dispatched) < 20 {
		t.Fatalf("dispatch scan found only %d commands: %v", len(dispatched), dispatched)
	}
}

// Each catalog entry prints its usage, description and described options.
func TestHelpDocumentsEveryCommand(t *testing.T) {
	option := regexp.MustCompile(`^  --[a-z-]+`)
	described := regexp.MustCompile(`^  --[a-z-]+(?: [a-z]+)? {2,}\S`)

	for _, doc := range commandDocs {
		t.Run(doc.name, func(t *testing.T) {
			args := append(strings.Fields(doc.name), "--help")
			output := runHelp(t, args...)

			if !strings.HasPrefix(output, "Usage: iris "+doc.name) || !strings.Contains(output, wrapText(doc.about, 80)) {
				t.Fatalf("incomplete help for %s:\n%s", doc.name, output)
			}

			assertDescribedOptions(t, doc.name, output, option, described)

			if alias := runHelp(t, append([]string{"help"}, strings.Fields(doc.name)...)...); alias != output {
				t.Fatalf("iris help %s differs from --help", doc.name)
			}
		})
	}
}

// The root help is the same for every spelling and names every next action
// and mode, so an agent can interpret any response from the help alone.
func TestHelpRootGuide(t *testing.T) {
	root := runHelp(t)

	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		if runHelp(t, args...) != root {
			t.Fatalf("root help differs for %v", args)
		}
	}

	for _, value := range append(slices.Clone(nextActions), actionModes...) {
		if !strings.Contains(root, value) {
			t.Errorf("root help omits %q", value)
		}
	}

	for _, section := range []string{"Agent workflow", "Contracts:", "Commands:", "next_action", "Exit codes"} {
		if !strings.Contains(root, section) {
			t.Errorf("root help omits %q", section)
		}
	}
}

// Options rendered for a command include their defaults.
func TestHelpShowsDefaults(t *testing.T) {
	output := runHelp(t, "await", "--help")
	if !strings.Contains(output, "--timeout duration") || !strings.Contains(output, "(default 30m0s)") {
		t.Fatalf("await help lacks its timeout default:\n%s", output)
	}
}

func assertDescribedOptions(t *testing.T, name, output string, option, described *regexp.Regexp) {
	t.Helper()

	for line := range strings.Lines(output) {
		if option.MatchString(line) && !described.MatchString(line) {
			t.Fatalf("undocumented option in %s: %q", name, line)
		}
	}
}

func runHelp(t *testing.T, args ...string) string {
	t.Helper()

	var stdout, stderr bytes.Buffer
	if code := NewApp(&stdout, &stderr).Run(context.Background(), args); code != 0 || stderr.Len() != 0 {
		t.Fatalf("iris %v exited %d: %s", args, code, stderr.String())
	}

	return stdout.String()
}

// dispatchedCommands reads the command names a dispatcher compares against,
// optionally limited to one function, and prefixes subcommand names.
func dispatchedCommands(t *testing.T, file, function, prefix string) []string {
	t.Helper()

	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	text := string(source)
	if function != "" {
		start := strings.Index(text, function)
		if start < 0 {
			t.Fatalf("missing dispatcher %s in %s", function, file)
		}

		text = text[start:]
		text = text[:strings.Index(text, "\n}\n")]
	}

	comparisons := regexp.MustCompile(`(?m)(?:case [^:\n]+:|args\[0\] == "[a-z-]+"|\[\]string\{[^}]*\}, args\[0\]\))`)
	word := regexp.MustCompile(`"([a-z][a-z-]*)"`)

	var result []string

	for _, comparison := range comparisons.FindAllString(text, -1) {
		for _, match := range word.FindAllStringSubmatch(comparison, -1) {
			name := prefix + match[1]
			if match[1] != "help" && !slices.Contains(result, name) {
				result = append(result, name)
			}
		}
	}

	return result
}
