// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package qemu

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	machinev1alpha1 "kraftkit.sh/api/machine/v1alpha1"
)

func TestLogsKeepsOutputOnPreambleLine(t *testing.T) {
	for name, tc := range map[string]struct {
		log  string
		want []string
	}{
		"kernel writes on the firmware's line": {
			log:  "SeaBIOS\r\n\nBooting from ROM..Powered by\r\nHello world!\r\n",
			want: []string{"Powered by\r", "Hello world!\r"},
		},
		"firmware ends its line first": {
			log:  "SeaBIOS\r\n\nBooting from ROM...\r\nHello world!\r\n",
			want: []string{"Hello world!\r"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			logFile := filepath.Join(t.TempDir(), "vm.log")
			if err := os.WriteFile(logFile, []byte(tc.log), 0o600); err != nil {
				t.Fatalf("writing log: %v", err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			lines, errs, err := (&machineV1alpha1Service{}).Logs(ctx, &machinev1alpha1.Machine{
				Spec: machinev1alpha1.MachineSpec{Architecture: "x86_64"},
				Status: machinev1alpha1.MachineStatus{
					LogFile:        logFile,
					PlatformConfig: QemuConfig{},
				},
			})
			if err != nil {
				t.Fatalf("reading logs: %v", err)
			}

			var got []string
			for len(got) < len(tc.want) {
				select {
				case line := <-lines:
					got = append(got, line)
				case <-errs:
					// The end of the file is reported here; more lines may follow.
				case <-ctx.Done():
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			}

			for i, want := range tc.want {
				if got[i] != want {
					t.Errorf("line %d: got %q, want %q", i, got[i], want)
				}
			}
		})
	}
}

func TestTrimLogPreamble(t *testing.T) {
	const preamble = "\x1bcSeaBIOS\r\n\nBooting from ROM.."

	for name, tc := range map[string]struct {
		arch string
		show bool
		log  string
		want string
	}{
		"kernel writes on the firmware's line": {
			arch: "x86_64",
			log:  preamble + "Powered by\r\nHello world!\r\n",
			want: "Powered by\r\nHello world!\r\n",
		},
		"firmware ends its line first": {
			arch: "x86_64",
			log:  preamble + ".\r\nHello world!\r\n",
			want: "Hello world!\r\n",
		},
		"nothing printed after the preamble": {
			arch: "x86_64",
			log:  preamble,
			want: "",
		},
		"no preamble": {
			arch: "x86_64",
			log:  "Hello world!\r\n",
			want: "Hello world!\r\n",
		},
		"preamble asked for": {
			arch: "x86_64",
			show: true,
			log:  preamble + "\r\n",
			want: preamble + "\r\n",
		},
		"other architecture": {
			arch: "arm64",
			log:  "Booting from ROM..kept\r\n",
			want: "Booting from ROM..kept\r\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			machine := &machinev1alpha1.Machine{
				Spec: machinev1alpha1.MachineSpec{Architecture: tc.arch},
				Status: machinev1alpha1.MachineStatus{
					PlatformConfig: QemuConfig{ShowSGABiosPreamble: tc.show},
				},
			}

			got, err := io.ReadAll(TrimLogPreamble(machine, strings.NewReader(tc.log)))
			if err != nil {
				t.Fatalf("reading log: %v", err)
			}

			if string(got) != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
