package patch

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/d2iq-labs/copacetic-action/pkg/image"
)

func TestWriteJSONHandlesNilPatch(t *testing.T) {
	tasks := []*Task{
		{
			Image: "nginx:1.29@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			Error: errors.New("images with digest references are not supported"),
		},
		{
			Image: "nginx:1.29",
			Patch: &image.ImagePatch{
				Patched: "ghcr.io/nutanix-cloud-native/dkp-container-images/docker.io/library/nginx:1.29-ntnx.0",
			},
		},
	}

	var buf bytes.Buffer
	err := WriteJSON(tasks, &buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), `"error":"images with digest references are not supported"`)
	assert.Contains(t, buf.String(), `"patched":"ghcr.io/nutanix-cloud-native/dkp-container-images/docker.io/library/nginx:1.29-ntnx.0"`)
}

func TestWriteMarkdownRendersValidTableAndErrors(t *testing.T) {
	report := Report{
		{
			Image:   "docker.io/nginxinc/nginx-unprivileged:1.29.5-alpine",
			Patched: "ghcr.io/nutanix-cloud-native/dkp-container-images/docker.io/nginxinc/nginx-unprivileged:1.29.5-alpine-ntnx.0",
		},
		{
			Image:  "broken/image:v1",
			Error:  "exit status 1",
			Output: "failed <bad>",
		},
	}

	var buf bytes.Buffer
	err := WriteMarkdown(context.Background(), report, &buf, false)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "## Patched images")
	assert.Contains(t, out, "<tbody><tr><td><code>docker.io/nginxinc/nginx-unprivileged:1.29.5-alpine</code></td><td><code>ghcr.io/nutanix-cloud-native/dkp-container-images/docker.io/nginxinc/nginx-unprivileged:1.29.5-alpine-ntnx.0</code></td><td></td></tr>")
	assert.Contains(t, out, "<tr><td><code>broken/image:v1</code></td><td></td><td><a href=\"#error-1\">View error</a></td></tr></tbody>")	
	assert.Contains(t, out, "## Errors")
	assert.Contains(t, out, "<pre>failed &lt;bad&gt;</pre>")
}

func TestRunReturnsTaskOnDigestRef(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	digestRef := "nginx@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	task, err := Run(context.Background(), digestRef, nil, "d2iq", false, logger)
	require.Error(t, err)
	require.NotNil(t, task)
	assert.Equal(t, digestRef, task.Image)
	assert.ErrorIs(t, task.Error, err)
}
