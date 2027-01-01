// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package utils

import (
	"errors"
	"fmt"
	"slices"

	machineapi "kraftkit.sh/api/machine/v1alpha1"
)

// MissingMachines returns an error which names every argument that is neither
// the name nor the ID of one of the machines, or nil if there is none.
func MissingMachines(machines []machineapi.Machine, args []string) error {
	var errs []error

	for _, arg := range args {
		if !slices.ContainsFunc(machines, func(machine machineapi.Machine) bool {
			return arg == machine.Name || arg == string(machine.UID)
		}) {
			errs = append(errs, fmt.Errorf("could not find instance %s", arg))
		}
	}

	return errors.Join(errs...)
}
