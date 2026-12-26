package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestBrokenDocumentationLink(t *testing.T) {
	root := t.TempDir()
	if err := checkLink(root, "README.md", "missing.md"); err == nil {
		t.Fatal("broken relative link passed")
	}

	if err := os.WriteFile(filepath.Join(root, "guide.md"), []byte("# Guide"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := checkLink(root, "README.md", "guide.md#start"); err != nil {
		t.Fatal(err)
	}
}

func TestDeliveryIdentityDrift(t *testing.T) {
	const plan = "| Slice 1 | inbox | feat/inbox | Add inbox | reports/inbox.md | ready |\n| T1.1 | Check inbox | build: check inbox | validation |"

	const tracker = "| Slice 1 | inbox | planned | feat/inbox | Add inbox | none | reports/inbox.md |\n| T1.1 | planned | build: check inbox | none | pending |"

	if err := checkIdentities(plan, tracker); err != nil {
		t.Fatal(err)
	}

	for _, drift := range []string{"feat/inbox", "Add inbox", "reports/inbox.md", "build: check inbox"} {
		if err := checkIdentities(plan, strings.Replace(tracker, drift, "changed", 1)); err == nil {
			t.Fatalf("changed identity %q passed", drift)
		}
	}
}

func TestMissingSchemaConstraint(t *testing.T) {
	model, err := readText("../../ops/default/spec/iris-model.md")
	if err != nil {
		t.Fatal(err)
	}

	drift := strings.Replace(model, "CHECK (project_low < project_high)", "CHECK (1)", 1)
	if err := probeSchema(t.Context(), drift); err == nil || !strings.Contains(err.Error(), "reversed pair") {
		t.Fatalf("missing pair constraint: %v", err)
	}
}

func TestAcceptanceMappingDrift(t *testing.T) {
	const first = "| 1. Inbox | Test inbox behavior | `TestInbox` | `make verify` |"

	const second = "| 2. Hooks | Test hook behavior | `TestProcessHooks` | `make test-integration` |"

	document := first + "\n" + second
	cases := map[string]string{"TestInbox": "", "TestProcessHooks": "integration"}
	gates := map[string]*regexp.Regexp{"integration": regexp.MustCompile("^TestProcess")}

	if err := checkAcceptanceRows(document, cases, gates); err != nil {
		t.Fatal(err)
	}

	for _, drift := range []string{"TestProcessHooks", "make test-integration"} {
		if err := checkAcceptanceRows(strings.Replace(document, drift, drift+"Missing", 1), cases, gates); err == nil {
			t.Fatalf("changed acceptance mapping %q passed", drift)
		}
	}

	if err := checkAcceptanceRows(strings.Replace(document, "2. Hooks", "3. Hooks", 1), cases, gates); err == nil {
		t.Fatal("skipped acceptance group passed")
	}

	gates["integration"] = regexp.MustCompile("^TestUnrelated")
	if err := checkAcceptanceRows(document, cases, gates); err == nil {
		t.Fatal("excluded integration test passed")
	}
}
