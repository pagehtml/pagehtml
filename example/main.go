// Command example reads and writes documents of PageHTML 1, by the text of its core.
//
//	example read <file.html>
//	example write <task.json> <out.html>
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 2 && args[0] == "read":
		err = readCommand(args[1])
	case len(args) == 3 && args[0] == "write":
		err = writeCommand(args[1], args[2])
	default:
		err = fmt.Errorf("usage: example read <file.html> | example write <task.json> <out.html>")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func readCommand(path string) error {
	b, err := readFile(path)
	if err != nil {
		return err
	}
	d, err := load(b, os.Stderr)
	if err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	out.SetIndent("", "  ")
	return out.Encode(read(d))
}
