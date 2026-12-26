// Command iris-check verifies the source contracts used by Iris's Make gates.
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: iris-check contracts|acceptance")
	}

	switch args[0] {
	case "contracts":
		for _, check := range []func() error{checkDocuments, checkDeliverySets, checkSchema, checkPublicContracts} {
			if err := check(); err != nil {
				return err
			}
		}

		return nil
	case "acceptance":
		return checkAcceptance()
	default:
		return fmt.Errorf("unknown check %q", args[0])
	}
}

func readText(path string) (string, error) {
	data, err := os.ReadFile(path)

	return string(data), err
}
