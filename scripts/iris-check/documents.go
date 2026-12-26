package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	markdownLink  = regexp.MustCompile(`!?\[[^\]]+\]\(([^\s)]+)\)`)
	operation     = regexp.MustCompile(`(?:projects|bridge|dump|prune)\.[a-z]+`)
	caseClause    = regexp.MustCompile(`case ([^:\n]+):`)
	schemaVersion = regexp.MustCompile(`storageSchemaVersion\s*=\s*(\d+)`)
)

func checkDocuments() error {
	output, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "*.md").Output()
	if err != nil {
		return err
	}

	root, err := filepath.Abs(".")
	if err != nil {
		return err
	}

	for name := range strings.SplitSeq(strings.TrimSuffix(string(output), "\x00"), "\x00") {
		if err := checkDocument(root, name); err != nil {
			return err
		}
	}

	return nil
}

func checkDocument(root, name string) error {
	document, err := readText(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if strings.TrimSpace(document) == "" {
		return fmt.Errorf("empty document: %s", name)
	}

	for _, match := range markdownLink.FindAllStringSubmatch(document, -1) {
		if strings.HasPrefix(match[0], "!") {
			continue
		}

		if err := checkLink(root, name, match[1]); err != nil {
			return err
		}
	}

	return nil
}

func checkLink(root, name, target string) error {
	link, err := url.Parse(strings.Trim(target, "<>"))
	if err != nil {
		return fmt.Errorf("invalid link in %s: %w", name, err)
	}

	if link.IsAbs() || link.Host != "" || link.Path == "" {
		return nil
	}

	path := link.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, filepath.Dir(name), path)
	}

	linked, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("broken relative link in %s: %s: %w", name, target, err)
	}

	relative, err := filepath.Rel(root, linked)
	if err != nil || !filepath.IsLocal(relative) {
		return fmt.Errorf("external local link in %s: %s", name, target)
	}

	return nil
}

func checkPublicContracts() error {
	document, err := readText("docs/reference/cli.md")
	if err != nil {
		return err
	}

	quoted := regexp.MustCompile("`(" + operation.String() + ")`")
	documented := matchingNames(quoted, document)

	implemented, err := implementedOperations()
	if err != nil {
		return err
	}

	if !sameKeys(documented, implemented) {
		return fmt.Errorf("operation reference drift: documented %v, implemented %v", documented, implemented)
	}

	return checkStorageVersion()
}

func matchingNames(pattern *regexp.Regexp, source string) map[string]bool {
	names := make(map[string]bool)
	for _, match := range pattern.FindAllStringSubmatch(source, -1) {
		names[match[1]] = true
	}

	return names
}

func implementedOperations() (map[string]bool, error) {
	paths, err := filepath.Glob("internal/iris/*.go")
	if err != nil {
		return nil, err
	}

	names := make(map[string]bool)
	quoted := regexp.MustCompile(`"(` + operation.String() + `)"`)

	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		source, err := readText(path)
		if err != nil {
			return nil, err
		}

		for _, clause := range caseClause.FindAllStringSubmatch(source, -1) {
			for name := range matchingNames(quoted, clause[1]) {
				names[name] = true
			}
		}
	}

	return names, nil
}

func checkStorageVersion() error {
	storage, err := readText("docs/reference/storage.md")
	if err != nil {
		return err
	}

	source, err := readText("internal/iris/migration.go")
	if err != nil {
		return err
	}

	version := schemaVersion.FindStringSubmatch(source)
	if version == nil || !strings.Contains(storage, "Storage schema version is "+version[1]+";") {
		return fmt.Errorf("storage version reference drift")
	}

	return nil
}
