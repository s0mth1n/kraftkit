// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package qemu

import (
	"context"
	"strings"
)

// preambleMarker starts the last message which the x86 firmware prints before
// it hands over to the kernel, e.g. "Booting from ROM...".
const preambleMarker = "Booting from "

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
