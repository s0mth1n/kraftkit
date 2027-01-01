// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package qemu

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strings"

	machinev1alpha1 "kraftkit.sh/api/machine/v1alpha1"
)

// preambleMarker starts the last message which the x86 firmware prints before
// it hands over to the kernel, e.g. "Booting from ROM...".
const preambleMarker = "Booting from "

// preambleLimit is how far into a log the end of the preamble is looked for.
const preambleLimit = 64 * 1024

// TrimLogPreamble returns log, which holds the console output of machine,
// without the firmware preamble.  The log is returned whole if the machine was
// asked to show the preamble or if there is none to be found.
func TrimLogPreamble(machine *machinev1alpha1.Machine, log io.Reader) io.Reader {
	qcfg, ok := machine.Status.PlatformConfig.(QemuConfig)
	if !ok || qcfg.ShowSGABiosPreamble || machine.Spec.Architecture != "x86_64" {
		return log
	}

	buffered := bufio.NewReaderSize(log, preambleLimit)

	// A short log ends before the limit, which is not an error here.
	head, _ := buffered.Peek(preambleLimit)

	marker := bytes.Index(head, []byte(preambleMarker))
	if marker < 0 {
		return buffered
	}

	end := len(head)
	if newline := bytes.IndexByte(head[marker:], '\n'); newline >= 0 {
		end = marker + newline + 1
	}

	rest, _ := trimPreambleLine(string(head[marker:end]))

	// Discard cannot fail for bytes which have already been peeked.
	_, _ = buffered.Discard(end)

	if rest == "" {
		return buffered
	}

	return io.MultiReader(strings.NewReader(rest), buffered)
}

// trimPreambleLine reports whether line holds the end of the firmware preamble
// and returns what follows it.  The kernel can start writing before the
// firmware has ended its line, so its first output may be on that same line.
func trimPreambleLine(line string) (string, bool) {
	_, after, found := strings.Cut(line, preambleMarker)
	if !found {
		return "", false
	}

	_, rest, _ := strings.Cut(after, "..")
	rest = strings.TrimLeft(rest, ".")
	if strings.TrimSpace(rest) == "" {
		return "", true
	}

	return rest, true
}

// prependLine returns a channel which yields first and then every line which is
// received from lines, until the context is cancelled.
func prependLine(ctx context.Context, first string, lines <-chan string) chan string {
	out := make(chan string)

	go func() {
		line := first
		for {
			select {
			case out <- line:
			case <-ctx.Done():
				return
			}

			select {
			case line = <-lines:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}
