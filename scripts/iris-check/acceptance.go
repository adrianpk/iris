package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	testFunction = regexp.MustCompile(`(?m)^func (Test\w+)\(t \*testing\.T\)`)
	buildTag     = regexp.MustCompile(`(?m)^//go:build (.+)$`)
	groupRow     = regexp.MustCompile(`^\| (\d+)\. `)
	namedTest    = regexp.MustCompile("`(Test\\w+)`")
	verifyDeps   = regexp.MustCompile(`(?m)^verify: (.+)$`)
	runSelector  = regexp.MustCompile(`-run '([^']+)'`)
)

func checkAcceptance() error {
	cases, err := sourceTests()
	if err != nil {
		return err
	}

	makefile, err := readText("Makefile")
	if err != nil {
		return err
	}

	gates, err := gateSelectors(makefile)
	if err != nil {
		return err
	}

	document, err := readText("docs/reference/acceptance.md")
	if err != nil {
		return err
	}

	return checkAcceptanceRows(document, cases, gates)
}

func sourceTests() (map[string]string, error) {
	paths, err := filepath.Glob("internal/iris/*_test.go")
	if err != nil {
		return nil, err
	}

	cases := make(map[string]string)

	for _, path := range paths {
		source, err := readText(path)
		if err != nil {
			return nil, err
		}

		tag := ""
		if match := buildTag.FindStringSubmatch(source); match != nil {
			tag = match[1]
		}

		for _, match := range testFunction.FindAllStringSubmatch(source, -1) {
			cases[match[1]] = tag
		}
	}

	return cases, nil
}

func gateSelectors(makefile string) (map[string]*regexp.Regexp, error) {
	deps := verifyDeps.FindStringSubmatch(makefile)
	if deps == nil {
		return nil, fmt.Errorf("missing verify dependencies")
	}

	for _, required := range []string{"lint-strict", "test", "contracts-check", "acceptance-check", "test-install"} {
		if !slices.Contains(strings.Fields(deps[1]), required) {
			return nil, fmt.Errorf("verify is missing %s", required)
		}
	}

	gates := make(map[string]*regexp.Regexp)

	for _, tag := range []string{"integration", "systemd", "bridge"} {
		selector, err := gateSelector(makefile, tag)
		if err != nil {
			return nil, err
		}

		gates[tag] = selector
	}

	return gates, nil
}

func gateSelector(makefile, tag string) (*regexp.Regexp, error) {
	rule := regexp.MustCompile(`(?m)^test-` + tag + `:\n((?:\t[^\n]*\n)+)`).FindStringSubmatch(makefile)
	if rule == nil || !slices.Contains(strings.Fields(rule[1]), "-tags="+tag) {
		return nil, fmt.Errorf("missing build tag in %s gate", tag)
	}

	selector := runSelector.FindStringSubmatch(rule[1])
	if selector == nil {
		return nil, fmt.Errorf("missing test selector in %s gate", tag)
	}

	return regexp.Compile(selector[1])
}

func checkAcceptanceRows(document string, cases map[string]string, gates map[string]*regexp.Regexp) error {
	expected := 1

	for line := range strings.SplitSeq(document, "\n") {
		match := groupRow.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		if match[1] != strconv.Itoa(expected) {
			return fmt.Errorf("expected consecutive acceptance group %d, got %s", expected, match[1])
		}

		if err := checkAcceptanceGroup(strings.Split(strings.Trim(line, "|"), "|"), cases, gates); err != nil {
			return fmt.Errorf("acceptance group %d: %w", expected, err)
		}

		expected++
	}

	if expected == 1 {
		return fmt.Errorf("no acceptance groups found")
	}

	return nil
}

func checkAcceptanceGroup(cells []string, cases map[string]string, gates map[string]*regexp.Regexp) error {
	if len(cells) != 4 {
		return fmt.Errorf("expected four acceptance columns")
	}

	tests := namedTest.FindAllStringSubmatch(cells[2], -1)
	if len(tests) == 0 {
		return fmt.Errorf("no mapped tests")
	}

	for _, match := range tests {
		if err := checkTestGate(match[1], cells[3], cases, gates); err != nil {
			return err
		}
	}

	return nil
}

func checkTestGate(name, declared string, cases map[string]string, gates map[string]*regexp.Regexp) error {
	tag, exists := cases[name]
	if !exists {
		return fmt.Errorf("missing acceptance case: %s", name)
	}

	gate := "make verify"

	if tag != "" {
		selector := gates[tag]
		if selector == nil || !selector.MatchString(name) {
			return fmt.Errorf("case outside actual gate selector: %s", name)
		}

		gate = "make test-" + tag
	}

	if !strings.Contains(declared, "`"+gate+"`") {
		return fmt.Errorf("case outside its declared gate: %s", name)
	}

	return nil
}
