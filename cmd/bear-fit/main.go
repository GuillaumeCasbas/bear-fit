// Command bear-fit exports a Suunto running session (.fit) to JSON or Markdown.
package main

import (
	"flag"
	"fmt"
	"os"

	"bear-fit/internal/render"
	"bear-fit/internal/workout"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "bear-fit:", err)
		os.Exit(1)
	}
}

func run() error {
	format := flag.String("format", "md", "output format: md or json")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: bear-fit [--format md|json] <file.fit>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		return fmt.Errorf("expected exactly one .fit file")
	}
	if *format != "json" && *format != "md" {
		return fmt.Errorf("unknown format %q (json or md)", *format)
	}

	f, err := os.Open(flag.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()

	w, err := workout.Read(f)
	if err != nil {
		return err
	}

	var out []byte
	if *format == "md" {
		out = render.Markdown(w)
	} else if out, err = render.JSON(w); err != nil {
		return err
	}

	name := fmt.Sprintf("workout-%s.%s", w.Date, *format)
	if err := os.WriteFile(name, out, 0o644); err != nil {
		return err
	}
	fmt.Println(name)
	return nil
}
