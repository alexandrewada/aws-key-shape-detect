package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"regexp"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "aws-key-shape-detect — Detect AKIA-shaped AWS keys\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	re:=regexp.MustCompile(`AKIA[0-9A-Z]{16}`); m:=re.FindAllString(in,-1)
	return fmt.Sprintf("count=%d", len(m)), nil
}
