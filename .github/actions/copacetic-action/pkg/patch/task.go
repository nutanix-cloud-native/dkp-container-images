package patch

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"

	"github.com/d2iq-labs/copacetic-action/pkg/image"
	"github.com/d2iq-labs/copacetic-action/pkg/registry"
)

type Task struct {
	Error error
	Patch *image.ImagePatch
	Image string
}

func Run(ctx context.Context, imageRef string, reg registry.Registry, imageTagSuffix string, debug bool, logger *slog.Logger) (*Task, error) {
	t := &Task{
		Image: imageRef,
	}
	withErr := func(t *Task, err error) *Task {
		t.Error = err
		return t
	}

	parsed, err := name.ParseReference(imageRef)
	if err != nil {
		return withErr(t, err), err
	}
	if _, ok := parsed.(name.Digest); ok {
		err := fmt.Errorf("images with digest references are not supported")
		return withErr(t, err), err
	}

	// Create new image patch record.
	imagePatch, err := image.NewImagePatch(ctx, imageRef, reg, imageTagSuffix)
	if err != nil {
		err = fmt.Errorf("failed to create image patch for %q: %w", imageRef, err)
		return withErr(t, err), err
	}
	logger.Info("processing image", "image", imagePatch)

	t.Patch = imagePatch

	// To avoid generating same patched image always scan the latest patched
	// tag in the patch registry and only build image if there are available
	// fixes that would change the latest patched version.
	report, err := image.Scan(ctx, imagePatch.Scanned, image.ScanFixableOS)
	if err != nil {
		return withErr(t, err), err
	}

	if len(report.Vulnerabilities()) == 0 {
		logger.Info("no fixable vulnerabilities found in scanned image", "scannedImage", imagePatch.Scanned)
		return t, nil
	}

	logger.Info(
		"found patchable vulnerabilities",
		"scanned", imagePatch.Scanned,
		"vulnerabilites", report.Vulnerabilities(),
	)

	buildId := strings.ToLower(rand.Text()[:5])
	logger.Info("generated unique buildId", "buildId", buildId)

	tmpDir, err := os.MkdirTemp("", fmt.Sprintf("patch-%s-", buildId))
	if err != nil {
		return withErr(t, err), err
	}
	logger.Info("created tmp dir", "tmpDir", tmpDir)
	defer func() {
		if debug {
			logger.Warn("debug enabled workdir not cleaned up", "path", tmpDir)
			return
		}
		os.RemoveAll(tmpDir)
	}()

	// Patch image
	buildTag := fmt.Sprintf("copa-patched-%s", buildId)
	err = image.PatchCVEs(ctx, imagePatch.Source, buildTag, tmpDir)
	if err != nil {
		return withErr(t, err), err
	}

	// Local image name built by copacetic
	patchedRef := imagePatch.SourceRef().Context().Tag(buildTag)
	logger.Info("regenerated image using copa", "patchedRef", patchedRef.String())

	patchedReport, err := image.Scan(ctx, patchedRef.String(), image.ScanFixableOS)
	if err != nil {
		return withErr(t, err), err
	}

	if slices.Equal(
		image.VulnerabilitiesIdsSorted(report.Vulnerabilities()),
		image.VulnerabilitiesIdsSorted(patchedReport.Vulnerabilities()),
	) {
		logger.Warn(
			"no vulnerabilties were fixed by running copa patch",
			"scannedImage", imagePatch.Scanned,
			"scanned", image.VulnerabilitiesIdsSorted(report.Vulnerabilities()),
			"patched", image.VulnerabilitiesIdsSorted(patchedReport.Vulnerabilities()),
		)
		return t, nil
	}

	// Add labels to the newly built image
	labels := map[string]string{
		"com.d2iq.source-image": imagePatch.Source,
	}
	if err := image.AddLabels(ctx, patchedRef, labels); err != nil {
		return withErr(t, err), err
	}

	// Push patched image from local docker daemon to the remote registry.
	{
		imagePatch.Patched, err = reg.ImageRef(imagePatch.Source, imagePatch.NextPatchedTag())
		if err != nil {
			return withErr(t, err), err
		}

		logger.Info("uploading image to registry", "patchedImage", imagePatch.Patched)
		if err := reg.Push(ctx, patchedRef.String(), imagePatch.Patched); err != nil {
			return withErr(t, err), err
		}
	}

	return t, nil
}
