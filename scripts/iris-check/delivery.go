package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	sliceRow = regexp.MustCompile(`^\| Slice \d+ \|`)
	taskRow  = regexp.MustCompile(`^\| T\d+\.\d+ \|`)
)

func checkDeliverySets() error {
	plans, err := filepath.Glob("ops/default/plan/*.md")
	if err != nil {
		return err
	}

	if len(plans) == 0 {
		return fmt.Errorf("no delivery plans found")
	}

	for _, path := range plans {
		if err := checkDeliveryPair(path); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}

	return checkAcceptedSpecs()
}

func checkDeliveryPair(path string) error {
	plan, err := readText(path)
	if err != nil {
		return err
	}

	tracker, err := readText(filepath.Join("ops/default/tracker", filepath.Base(path)))
	if err != nil {
		return err
	}

	return checkIdentities(plan, tracker)
}

func checkIdentities(plan, tracker string) error {
	plannedSlices, err := deliveryRows(plan, sliceRow, 5)
	if err != nil {
		return err
	}

	trackedSlices, err := deliveryRows(tracker, sliceRow, 7)
	if err != nil {
		return err
	}

	if err := checkSlices(plannedSlices, trackedSlices); err != nil {
		return err
	}

	plannedTasks, err := deliveryRows(plan, taskRow, 3)
	if err != nil {
		return err
	}

	trackedTasks, err := deliveryRows(tracker, taskRow, 3)
	if err != nil {
		return err
	}

	return checkTasks(plannedTasks, trackedTasks)
}

func deliveryRows(document string, pattern *regexp.Regexp, width int) (map[string][]string, error) {
	rows := make(map[string][]string)

	for line := range strings.SplitSeq(document, "\n") {
		if !pattern.MatchString(line) {
			continue
		}

		cells := tableCells(line)
		if len(cells) < width || rows[cells[0]] != nil {
			return nil, fmt.Errorf("invalid or duplicate delivery row: %s", line)
		}

		rows[cells[0]] = cells
	}

	return rows, nil
}

func tableCells(line string) []string {
	cells := strings.Split(strings.Trim(line, "|"), "|")
	for i, cell := range cells {
		cells[i] = strings.Trim(strings.TrimSpace(cell), "`")
	}

	return cells
}

func checkSlices(planned, tracked map[string][]string) error {
	if len(planned) == 0 || !sameKeys(planned, tracked) {
		return fmt.Errorf("plan and tracker must list the same slices")
	}

	for number := 1; number <= len(planned); number++ {
		key := fmt.Sprintf("Slice %d", number)
		p, t := planned[key], tracked[key]

		if p == nil || p[2] != t[3] || p[3] != t[4] || p[4] != t[6] || slices.Contains(p[2:5], "") {
			return fmt.Errorf("slice identity mismatch: %s", key)
		}
	}

	return nil
}

func checkTasks(planned, tracked map[string][]string) error {
	if len(planned) == 0 || !sameKeys(planned, tracked) {
		return fmt.Errorf("plan and tracker must list the same tasks")
	}

	for key, row := range planned {
		if row[2] == "" || row[2] != tracked[key][2] {
			return fmt.Errorf("task commit identity mismatch: %s", key)
		}
	}

	return nil
}

func sameKeys[V any](first, second map[string]V) bool {
	return maps.EqualFunc(first, second, func(V, V) bool { return true })
}

func checkAcceptedSpecs() error {
	for _, path := range []string{"iris.md", "iris-model.md"} {
		info, err := os.Stat(filepath.Join("ops/default/spec", path))
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("missing accepted specification: %s", path)
		}
	}

	for _, path := range []string{"iris-draft.md", "iris-draft-model.md"} {
		_, err := os.Stat(filepath.Join("ops/default/spec/drafts", path))
		if !os.IsNotExist(err) {
			return fmt.Errorf("obsolete draft path must be absent: %s", path)
		}
	}

	return nil
}
