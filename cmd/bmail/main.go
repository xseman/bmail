// Command bmail prints the transactions of bank notices, one line of JSON for
// each mail.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/xseman/bmail"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run reads the files, or the standard input without any, and returns the exit
// code. A mail that cannot be read does not stop the others.
func run(files []string, stdin io.Reader, stdout, stderr io.Writer) int {
	output := json.NewEncoder(stdout)
	output.SetEscapeHTML(false)

	code := 0

	report := func(name string, notice bmail.Notice, err error) {
		if err == nil {
			err = output.Encode(notice)
		}

		if err != nil {
			fmt.Fprintf(stderr, "bmail: %s: %v\n", name, err)

			code = 1
		}
	}

	if len(files) == 0 {
		notice, err := parse(stdin)
		report("stdin", notice, err)
	}

	for _, name := range files {
		notice, err := parseFile(name)
		report(name, notice, err)
	}

	return code
}

func parseFile(name string) (bmail.Notice, error) {
	file, err := os.Open(name)
	if err != nil {
		return bmail.Notice{}, err
	}
	defer file.Close() //nolint:errcheck // the file was only read

	return parse(file)
}

func parse(r io.Reader) (bmail.Notice, error) {
	message, err := bmail.Read(r)
	if err != nil {
		return bmail.Notice{}, err
	}

	return bmail.Parse(message)
}
