// Search one UTF-8 text file for a literal substring.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

func run() int {
	query := flag.String("query", "", "literal text to find, required")
	ignoreCase := flag.Bool("ignore-case", false, "compare after converting text to lowercase")
	flag.Parse()
	if flag.NArg() != 1 || *query == "" {
		fmt.Fprintln(os.Stderr, "Usage: mini-grep -query TEXT [-ignore-case] FILE")
		return 2
	}
	file, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
	defer file.Close()
	needle := *query
	if *ignoreCase {
		needle = strings.ToLower(needle)
	}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 2*1024*1024)
	lineNumber, matches := 0, 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if !utf8.ValidString(line) {
			fmt.Fprintf(os.Stderr, "Error: line %d is not valid UTF-8.\n", lineNumber)
			return 2
		}
		searchText := line
		if *ignoreCase {
			searchText = strings.ToLower(searchText)
		}
		if strings.Contains(searchText, needle) {
			fmt.Printf("%d:%s\n", lineNumber, line)
			matches++
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Read error:", err)
		return 2
	}
	if matches == 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
