//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func fail(s string) { fmt.Println(s) }

func hide(*exec.Cmd) {}
