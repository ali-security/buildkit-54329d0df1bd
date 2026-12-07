package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	tmpdir := t.TempDir()
	w := &runcExecutor{
		root:    filepath.Join(tmpdir, "executor"),
		running: make(map[string]chan error),
	}
	require.NoError(t, os.MkdirAll(w.root, 0o700))

	for _, id := range []string{"../escape", "foo/../../escape", "/escape", "..", "foo/bar"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
		require.Empty(t, w.running)
	}

	// nothing may be created outside of the executor root
	_, err := os.Stat(filepath.Join(tmpdir, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
