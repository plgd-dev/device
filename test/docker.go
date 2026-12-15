// ************************************************************************
// Copyright (C) 2022 plgd.dev, s.r.o.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
// ************************************************************************

package test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const dockerCommandTimeout = time.Minute

// runDocker runs a docker command. It does not use the canceled context of a finished test, so it also works
// from t.Cleanup.
func runDocker(t *testing.T, args ...string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), dockerCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...) // NOSONAR: test helper, docker is resolved from the PATH of the test environment
	err := cmd.Run()
	require.NoError(t, err)
}

func DockerStopDevsim(t *testing.T) {
	runDocker(t, "kill", DockerDevsimName)
}

func DockerStartDevsim(t *testing.T) {
	runDocker(t, "start", DockerDevsimName)
}
