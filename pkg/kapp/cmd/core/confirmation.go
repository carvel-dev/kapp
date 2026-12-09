// Copyright 2024 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package core

import (
	"os"
	"runtime"

	"github.com/cppforlife/go-cli-ui/ui"
	"golang.org/x/term"
)

// AskForConfirmation reads the answer from the controlling terminal when
// stdin is redirected (e.g. -f - or a shell loop) but output is a terminal,
// so that piped data is not consumed as the answer. Without a terminal it
// falls back to stdin, keeping `echo y | kapp ...` working in CI.
func AskForConfirmation(ui ui.UI) error {
	if !ui.IsInteractive() || term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return ui.AskForConfirmation()
	}

	ttyPath := "/dev/tty"
	if runtime.GOOS == "windows" {
		ttyPath = "CONIN$"
	}

	tty, err := os.OpenFile(ttyPath, os.O_RDWR, 0)
	if err != nil {
		return ui.AskForConfirmation()
	}
	defer tty.Close()

	// go-interact reads os.Stdin at the time of the prompt
	stdin := os.Stdin
	os.Stdin = tty
	defer func() { os.Stdin = stdin }()

	return ui.AskForConfirmation()
}
