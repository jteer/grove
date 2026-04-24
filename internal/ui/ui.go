// Package ui provides terminal colour helpers and logging functions.
package ui

import (
	"fmt"
	"os"
)

var (
	Green  = color("\033[32m")
	Yellow = color("\033[33m")
	Cyan   = color("\033[36m")
	Bold   = color("\033[1m")
	Reset  = color("\033[0m")
	Dim    = color("\033[2m")
	Red    = color("\033[31m")
)

func color(code string) string {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return ""
	}
	return code
}

func Infof(format string, a ...any) {
	fmt.Fprintf(os.Stderr, Green+"  → "+Reset+format+"\n", a...)
}

func Warnf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, Yellow+"  ! "+Reset+format+"\n", a...)
}

func Headf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, Bold+Cyan+format+Reset+"\n", a...)
}

func Dimf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, Dim+format+Reset+"\n", a...)
}

func Errorf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, Red+"error: "+Reset+format+"\n", a...)
}
