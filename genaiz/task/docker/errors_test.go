package docker

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDockerErrors_BuildImageNotFound(t *testing.T) {
	var testError = Errors.BuildImageNotFound()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.BuildImageNotFound(), testError)
}

func TestDockerErrors_BuildImageRebuildRequired(t *testing.T) {
	var testError = Errors.BuildImageRebuildRequired()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.BuildImageRebuildRequired(), testError)
}

func TestDockerErrors_BuildSecretEnvMissing(t *testing.T) {
	var testError = Errors.BuildSecretEnvMissing("MY_ENV")

	assert.NotNil(t, testError)
	assert.ErrorIs(t, testError, Errors.buildSecretEnvMissing)
}

func TestDockerErrors_BuildSecretInvalid(t *testing.T) {
	var testError = Errors.BuildSecretInvalid()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.BuildSecretInvalid(), testError)
}

func TestDockerErrors_BuildSecretPathUnreadable(t *testing.T) {
	var testPath = filepath.Join(t.TempDir(), "notExisting")
	var testError = Errors.BuildSecretPathUnreadable(testPath)

	assert.NotNil(t, testError)
	assert.ErrorIs(t, testError, Errors.buildSecretPathUnreadable)
}

func TestDockerErrors_BuildSecretUnknown(t *testing.T) {
	var testError = Errors.BuildSecretUnknown()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.BuildSecretUnknown(), testError)
}

func TestDockerErrors_ContainerNameRequired(t *testing.T) {
	var testError = Errors.ContainerNameRequired()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.ContainerNameRequired(), testError)
}

func TestDockerErrors_ContainerNotFound(t *testing.T) {
	var testError = Errors.ContainerNotFound()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.ContainerNotFound(), testError)
}

func TestDockerErrors_ListImageNotFound(t *testing.T) {
	var testError = Errors.ListImageNotFound("image")

	assert.NotNil(t, testError)
	assert.ErrorIs(t, testError, Errors.listImageNotFound)
}

func TestDockerErrors_PushImageConflict(t *testing.T) {
	var testError = Errors.PushImageConflict()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageConflict(), testError)
}

func TestDockerErrors_PushImageInactive(t *testing.T) {
	var testError = Errors.PushImageInactive()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageInactive(), testError)
}

func TestDockerErrors_PushImageNeutral(t *testing.T) {
	var testError = Errors.PushImageNeutral()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageNeutral(), testError)
}

func TestDockerErrors_PushImageNoBuild(t *testing.T) {
	var testError = Errors.PushImageNoBuild()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageNoBuild(), testError)
}

func TestDockerErrors_PushImageNoProvision(t *testing.T) {
	var testError = Errors.PushImageNoProvision()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageNoProvision(), testError)
}

func TestDockerErrors_PushImageUnknownRepoDigest(t *testing.T) {
	var testError = Errors.PushImageUnknownRepoDigest()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageUnknownRepoDigest(), testError)
}

func TestDockerErrors_PushImageUnrecognizedResponse(t *testing.T) {
	var testError = Errors.PushImageUnrecognizedResponse()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.PushImageUnrecognizedResponse(), testError)
}

func TestDockerErrors_RunImageNotFound(t *testing.T) {
	var testError = Errors.RunImageNotFound()

	assert.NotNil(t, testError)
	assert.ErrorIs(t, Errors.RunImageNotFound(), testError)
}
