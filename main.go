package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], time.Now(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, now time.Time, out io.Writer) error {
	count := 5
	var exprParts []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			printUsage(out)
			return nil
		case arg == "--count" || arg == "-count":
			i++
			if i >= len(args) {
				return fmt.Errorf("--count requires a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("invalid count %q", args[i])
			}
			count = n
		case strings.HasPrefix(arg, "--count="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--count="))
			if err != nil {
				return fmt.Errorf("invalid count in %q", arg)
			}
			count = n
		case strings.HasPrefix(arg, "-"):
			return fmt.Errorf("unknown flag %q", arg)
		default:
			exprParts = append(exprParts, arg)
		}
	}
	if count < 1 || count > 1000 {
		return fmt.Errorf("count must be between 1 and 1000")
	}
	expr := strings.Join(exprParts, " ")
	if expr == "" {
		return fmt.Errorf("usage: cronnext <cron expression> [--count N]")
	}
	sched, err := parseCron(expr)
	if err != nil {
		return err
	}
	cursor := now
	for i := 0; i < count; i++ {
		next, ok := sched.Next(cursor)
		if !ok {
			return fmt.Errorf("no matching run time found")
		}
		fmt.Fprintln(out, next.Format("2006-01-02 15:04 MST"))
		cursor = next
	}
	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: cronnext <cron expression> [--count N]")
	fmt.Fprintln(w, "examples:")
	fmt.Fprintln(w, "  cronnext 0,15,30,45 --count 5")
	fmt.Fprintln(w, "  cronnext \"*/15 9-17 * * mon-fri\" --count 3")
}
