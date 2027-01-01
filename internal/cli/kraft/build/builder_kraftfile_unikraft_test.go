// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package build

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"kraftkit.sh/config"
	"kraftkit.sh/unikraft/app"
)

// Unikraft asks for input when there is no .config file, so a build which may
// not create one has to stop before it reaches make.
func TestBuildNoConfigureWithoutConfig(t *testing.T) {
	ctx := config.WithConfigManager(context.Background(), &config.ConfigManager[config.KraftKit]{
		Config: &config.KraftKit{},
	})

	workdir := t.TempDir()
	project, err := app.NewProjectFromOptions(ctx,
		app.WithProjectWorkdir(workdir),
		app.WithProjectKraftfileFromBytes([]byte(`
spec: v0.6
name: hello
unikraft: stable
targets:
- qemu/x86_64
`)),
	)
	if err != nil {
		t.Fatalf("loading project: %v", err)
	}

	err = (&builderKraftfileUnikraft{}).Build(ctx, &BuildOptions{
		NoConfigure: true,
		Project:     project,
		Target:      &project.Targets()[0],
		Workdir:     workdir,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	want := filepath.Join(workdir, ".config.hello_qemu-x86_64")
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected the error to name %s, got: %v", want, err)
	}
}
