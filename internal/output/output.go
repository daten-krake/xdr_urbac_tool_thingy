package output

import (
	"fmt"
	"os"
)

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
	gray   = "\033[90m"
)

func Info(msg string)    { fmt.Printf("%s%s%s\n", cyan, msg, reset) }
func Success(msg string) { fmt.Printf("%s%s%s\n", green, msg, reset) }
func Warn(msg string)    { fmt.Printf("%s%s%s\n", yellow, msg, reset) }
func Error(msg string)   { fmt.Fprintf(os.Stderr, "%s%s%s\n", red, msg, reset) }
func Gray(msg string)    { fmt.Printf("%s%s%s\n", gray, msg, reset) }
