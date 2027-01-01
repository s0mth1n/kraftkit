// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package utils

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
)

func TestMissingMachines(t *testing.T) {
	machines := []machineapi.Machine{
		{ObjectMeta: metav1.ObjectMeta{Name: "web", UID: "111"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "database", UID: "222"}},
	}

	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"by name and ID": {args: []string{"web", "222"}},
		"no arguments":   {},
		"one unknown": {
			args: []string{"web", "databse"},
			want: "could not find instance databse",
		},
		"several unknown": {
			args: []string{"wbe", "web", "333"},
			want: "could not find instance wbe\ncould not find instance 333",
		},
	} {
		t.Run(name, func(t *testing.T) {
			var got string
			if err := MissingMachines(machines, tc.args); err != nil {
				got = err.Error()
			}

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
