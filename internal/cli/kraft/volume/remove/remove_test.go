// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2027, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package remove

import (
	"context"
	"testing"

	"kraftkit.sh/config"
)

func TestRemoveUnknownVolume(t *testing.T) {
	ctx := config.WithConfigManager(context.Background(), &config.ConfigManager[config.KraftKit]{
		Config: &config.KraftKit{RuntimeDir: t.TempDir()},
	})

	err := (&RemoveOptions{Driver: "9pfs"}).Run(ctx, []string{"nosuch"})
	if err == nil || err.Error() != "could not find volume nosuch" {
		t.Errorf("expected the volume to be reported as missing, got: %v", err)
	}
}
