// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package start

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
)

func TestStartOptionsLogOptions(t *testing.T) {
	opts := StartOptions{
		NoPrefix:   true,
		Platform:   "qemu",
		Prefix:     "app",
		PrefixName: true,
	}

	logOpts := opts.logOptions()

	if !logOpts.Follow {
		t.Error("logOptions() should always follow")
	}
	if !logOpts.NoPrefix {
		t.Error("logOptions() did not carry NoPrefix")
	}
	if logOpts.Platform != "qemu" {
		t.Errorf("logOptions().Platform = %q, want %q", logOpts.Platform, "qemu")
	}
	if logOpts.Prefix != "app" {
		t.Errorf("logOptions().Prefix = %q, want %q", logOpts.Prefix, "app")
	}
	if !logOpts.PrefixName {
		t.Error("logOptions() did not carry PrefixName")
	}
}

func TestSelectMachines(t *testing.T) {
	machines := []machineapi.Machine{
		{ObjectMeta: metav1.ObjectMeta{Name: "web", UID: "111"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "database", UID: "222"}},
	}

	selected, err := selectMachines(machines, []string{"222", "web"})
	if err != nil {
		t.Fatalf("selecting machines: %v", err)
	}
	if len(selected) != 2 || selected[0].Name != "database" || selected[1].Name != "web" {
		t.Errorf("selected the wrong machines: %v", selected)
	}

	_, err = selectMachines(machines, []string{"web", "databse"})
	if err == nil || err.Error() != "could not find instance databse" {
		t.Errorf("expected the unknown machine to be named, got: %v", err)
	}
}
