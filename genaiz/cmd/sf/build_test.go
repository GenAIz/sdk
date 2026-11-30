package sf

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"

	"genaiz.com/genaiz-lib/lang/filez"
	"genaiz.com/genaiz-lib/mock"
	"genaiz.com/genaiz/cli"
	"genaiz.com/genaiz/config"
	"genaiz.com/genaiz/task"
	"genaiz.com/genaiz/task/docker"
)

func TestBuildExecutor_Display(t *testing.T) {
	var testOutput = new(bytes.Buffer)
	var testLedger = config.NewBuilder().
		WithViper(viper.New()).
		WithOutput(io.Writer(testOutput)).
		Build()
	var expectedDockerContext = "context"
	var testDockerContext = cli.Options.Docker.ContextPath().BuildStringOption()
	var expectedDockerFile = "file"
	var testDockerFile = cli.Options.Docker.FilePath().BuildStringOption()
	var expectedDockerRepo = "repo"
	var testDockerRepo = cli.Options.Docker.Repository().BuildStringOption()
	var expectedDockerVersion = "version"
	var testDockerVersion = cli.Options.Docker.Version().BuildStringOption()
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli: &Cli{
				optionDockerContext: testDockerContext,
				optionDockerFile:    testDockerFile,
				optionDockerRepo:    testDockerRepo,
				optionDockerVersion: testDockerVersion,
			},
		},
	}

	testLedger.Register(&cobra.Command{}, testDockerContext, testDockerFile, testDockerRepo, testDockerVersion)
	testLedger.InitValue(testDockerContext, expectedDockerContext)
	testLedger.InitValue(testDockerFile, expectedDockerFile)
	testLedger.InitValue(testDockerRepo, expectedDockerRepo)
	testLedger.InitValue(testDockerVersion, expectedDockerVersion)
	testExecutor.Display()
	actual := testOutput.String()
	assert.Regexp(t, regexp.MustCompile(testDockerContext.Param+`:[\s\t]*`+expectedDockerContext), actual)
	assert.Regexp(t, regexp.MustCompile(testDockerFile.Param+`:[\s\t]*`+expectedDockerFile), actual)
	assert.Regexp(t, regexp.MustCompile(testDockerRepo.Param+`:[\s\t]*`+expectedDockerRepo), actual)
	assert.Regexp(t, regexp.MustCompile(testDockerVersion.Param+`:[\s\t]*`+expectedDockerVersion), actual)
}

func TestBuildExecutor_Pretend(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().
		WithLogger(getTestLogger()).
		WithViper(testViper).
		Build()
	var calledBuild = false
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli:    NewSfCli(nil, nil, nil),
		},
		BuildOptions: NewBuildOptions(),

		buildTaskFactory: newBuildTaskPretendStub(&calledBuild),
	}

	if tmpFile, err := os.Create(filepath.Join(testDir, "GDockerfile")); err == nil {
		var fileName = tmpFile.Name()

		defer filez.CloseSilently(tmpFile)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fileName)
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, filepath.Dir(fileName))
		testExecutor.Pretend()
		assert.True(t, calledBuild)
	} else {
		assert.NoError(t, err)
	}
}

func TestBuildExecutor_Pretend_LegacySecrets(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().
		WithLogger(getTestLogger()).
		WithViper(testViper).
		Build()
	var calledBuild = false
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli:    NewSfCli(nil, nil, nil),
		},
		BuildOptions: NewBuildOptions(),

		buildTaskFactory: newBuildTaskPretendStub(&calledBuild),
	}

	if tmpFile, err := os.Create(filepath.Join(testDir, "GDockerfile")); err == nil {
		var patch = mock.Patches{T: t}.OsExit(func(int) {})
		var fileName = tmpFile.Name()

		defer patch.Unpatch()
		defer filez.CloseSilently(tmpFile)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fileName)
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, filepath.Dir(fileName))
		testViper.Set(testExecutor.BuildOptions.optionSecrets.Key, "id=SomeId,src=../")
		testViper.Set(testExecutor.BuildOptions.optionLegacy.Key, true)
		testExecutor.Pretend()
		assert.False(t, calledBuild)
		assert.True(t, patch.Called)
		assert.EqualValues(t, 1, patch.CalledWith)
	} else {
		assert.NoError(t, err)
	}
}

func TestBuildExecutor_Proceed(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().
		WithLogger(getTestLogger()).
		WithViper(testViper).
		Build()
	var calledBuild = false
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli:    NewSfCli(nil, nil, nil),
		},
		BuildOptions: NewBuildOptions(),

		buildTaskFactory: newBuildTaskCompleteStub(&calledBuild),
	}

	if tmpFile, err := os.Create(filepath.Join(testDir, "GDockerfile")); err == nil {
		var fileName = tmpFile.Name()

		defer filez.CloseSilently(tmpFile)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fileName)
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, filepath.Dir(fileName))
		testLedger.InitLogging()
		testExecutor.Proceed()
		assert.True(t, calledBuild)
	} else {
		assert.NoError(t, err)
	}
}

func TestBuildExecutor_Proceed_LegacySecrets(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().
		WithLogger(getTestLogger()).
		WithViper(testViper).
		Build()
	var calledBuild = false
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli:    NewSfCli(nil, nil, nil),
		},
		BuildOptions: NewBuildOptions(),

		buildTaskFactory: newBuildTaskCompleteStub(&calledBuild),
	}

	if tmpFile, err := os.Create(filepath.Join(testDir, "GDockerfile")); err == nil {
		var patch = mock.Patches{T: t}.OsExit(func(int) {})
		var fileName = tmpFile.Name()

		defer patch.Unpatch()
		defer filez.CloseSilently(tmpFile)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fileName)
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, filepath.Dir(fileName))
		testViper.Set(testExecutor.BuildOptions.optionSecrets.Key, []string{"id=SomeId", "src=../", "id=another", "id=lastCase,"})
		testViper.Set(testExecutor.BuildOptions.optionLegacy.Key, true)
		testLedger.InitLogging()
		testExecutor.Proceed()
		assert.False(t, calledBuild)
		assert.True(t, patch.Called)
		assert.EqualValues(t, 1, patch.CalledWith)
	} else {
		assert.NoError(t, err)
	}
}

func TestBuildExecutor_Proceed_WithBuildArgs(t *testing.T) {
	var capturedBuild docker.BuildParams
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().
		WithViper(testViper).
		Build()
	var expectedArg1 = "TEST=value"
	var expectedArg2 = "TEST_2=$TEST_KEY"
	// This edge cases will not be processed by the command
	var expectedArg3 = "TEST_EDGE=edgeValue=$edge"
	var expectedPlatform = "expectedPlatform"
	var testExecutor = &BuildExecutor{
		BaseExecutor: BaseExecutor{
			Ledger: testLedger,
			Cli:    NewSfCli(nil, nil, nil),
		},
		BuildOptions: NewBuildOptions(),

		buildTaskFactory: newBuildTaskCompleteCapture(&capturedBuild),
	}

	if tmpFile, err := os.Create(filepath.Join(testDir, "GDockerfile")); err == nil {
		var fileName = tmpFile.Name()

		t.Setenv("TEST_KEY", "value2")

		defer filez.CloseSilently(tmpFile)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fileName)
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, filepath.Dir(fileName))
		testViper.Set(testExecutor.optionBuildArgs.Key, []string{expectedArg1, expectedArg2, expectedArg3})
		testViper.Set(testExecutor.optionPlatform.Key, expectedPlatform)
		testLedger.InitLogging()
		testExecutor.Proceed()
		assert.NotEmpty(t, capturedBuild)
		assert.Equal(t, 3, len(capturedBuild.BuildArgs))
		assert.Equal(t, expectedArg1, capturedBuild.BuildArgs[0])
		assert.Equal(t, "TEST_2=value2", capturedBuild.BuildArgs[1])
		assert.Equal(t, "TEST_EDGE=edgeValue=$edge", capturedBuild.BuildArgs[2])
		assert.Equal(t, expectedPlatform, capturedBuild.Platform)
	} else {
		assert.NoError(t, err)
	}
}

func TestNewBuildExecutor(t *testing.T) {
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithViper(testViper).Build()
	var testOptions = NewBuildOptions()
	var testExecutor = NewBuildExecutor(context.Background(), testLedger, nil, testOptions)
	var testTask *task.Task[docker.BuildParams]

	testTask = testExecutor.buildTaskFactory()
	assert.NotEqual(t, docker.BuildTasks.LegacyTaskFactory().Name, testTask.Name)
	testViper.Set(testOptions.optionLegacy.Key, "true")
	testTask = testExecutor.buildTaskFactory()
	assert.Equal(t, docker.BuildTasks.LegacyTaskFactory().Name, testTask.Name)
}

func TestNewBuild(t *testing.T) {
	var buildCompleted = false
	var testOutput = new(bytes.Buffer)
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithOutput(io.Writer(testOutput)).WithViper(testViper).Build()
	var testCli = &Cli{
		BaseCli: cli.BaseCli{
			Dry: func(ledger *config.Ledger) bool {
				return true
			},
		},
		optionDockerContext: cli.Options.Docker.ContextPath().BuildStringOption(),
		optionDockerFile:    cli.Options.Docker.FilePath().BuildStringOption(),
		optionDockerRepo:    cli.Options.Docker.Repository().BuildStringOption(),
		optionDockerVersion: cli.Options.Docker.Version().BuildStringOption(),
	}
	var testBuild = NewBuild(testLedger, testCli)

	testBuild.PostRun = func(cmd *cobra.Command, args []string) {
		buildCompleted = true
	}
	assert.NoError(t, testBuild.Execute())
	assert.True(t, buildCompleted)
	assert.NotEmpty(t, testOutput.String())
}

func Test_makeBuildParamsCwdContext(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithViper(testViper).Build()
	var testExecutor = &BaseExecutor{
		Cli: &Cli{
			optionDockerContext: cli.Options.Docker.ContextPath().BuildStringOption(),
			optionDockerFile:    cli.Options.Docker.FilePath().BuildStringOption(),
			optionDockerRepo:    cli.Options.Docker.Repository().BuildStringOption(),
			optionDockerVersion: cli.Options.Docker.Version().BuildStringOption(),
		},
		Ledger: testLedger,
	}

	if fd, err := os.Create(filepath.Join(testDir, "Dockerfile")); err == nil {
		defer filez.CloseSilently(fd)
		t.Chdir(testDir)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, testDir)
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, filepath.Join(testDir, "Dockerfile"))
		testParam := makeBuildParams(testExecutor, NewBuildOptions())
		assert.EqualValues(t, ".", testParam.DockerContext)
		assert.Empty(t, testParam.Dockerfile)
	}
}

func Test_makeBuildParamsCwdModule(t *testing.T) {
	var testDir = t.TempDir()
	var expectedModule = "ModuleA"
	var expectedFile = "Dockerfile2"
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithViper(testViper).Build()
	var testExecutor = &BaseExecutor{
		Cli: &Cli{
			optionDockerContext: cli.Options.Docker.ContextPath().BuildStringOption(),
			optionDockerFile:    cli.Options.Docker.FilePath().BuildStringOption(),
			optionDockerRepo:    cli.Options.Docker.Repository().BuildStringOption(),
			optionDockerVersion: cli.Options.Docker.Version().BuildStringOption(),
		},
		Ledger: testLedger,
	}

	if fd, err := filez.CreateRecursive(filepath.Join(testDir, expectedModule), expectedFile); err == nil {
		defer filez.CloseSilently(fd)
		t.Chdir(testDir)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, testDir)
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fd.Name())
		testParam := makeBuildParams(testExecutor, NewBuildOptions())
		assert.EqualValues(t, ".", testParam.DockerContext)
		assert.EqualValues(t, filepath.Join(expectedModule, expectedFile), testParam.Dockerfile)
	}
}

func Test_makeBuildParamsCwdNotStandard(t *testing.T) {
	var testDir = t.TempDir()
	var expectedFile = "Dockerfile3"
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithViper(testViper).Build()
	var testExecutor = &BaseExecutor{
		Cli: &Cli{
			optionDockerContext: cli.Options.Docker.ContextPath().BuildStringOption(),
			optionDockerFile:    cli.Options.Docker.FilePath().BuildStringOption(),
			optionDockerRepo:    cli.Options.Docker.Repository().BuildStringOption(),
			optionDockerVersion: cli.Options.Docker.Version().BuildStringOption(),
		},
		Ledger: testLedger,
	}

	if fd, err := filez.CreateRecursive(testDir, expectedFile); err == nil {
		defer filez.CloseSilently(fd)
		t.Chdir(testDir)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, testDir)
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, filepath.Join(testDir, expectedFile))
		testParam := makeBuildParams(testExecutor, NewBuildOptions())
		assert.EqualValues(t, ".", testParam.DockerContext)
		assert.EqualValues(t, expectedFile, testParam.Dockerfile)
	}
}

func Test_makeBuildParamsExternalContext(t *testing.T) {
	var testDir = t.TempDir()
	var testViper = viper.New()
	var testLedger = config.NewBuilder().WithViper(testViper).Build()
	var testExecutor = &BaseExecutor{
		Cli: &Cli{
			optionDockerContext: cli.Options.Docker.ContextPath().BuildStringOption(),
			optionDockerFile:    cli.Options.Docker.FilePath().BuildStringOption(),
			optionDockerRepo:    cli.Options.Docker.Repository().BuildStringOption(),
			optionDockerVersion: cli.Options.Docker.Version().BuildStringOption(),
		},
		Ledger: testLedger,
	}

	if fd, err := os.Create(filepath.Join(testDir, "Dockerfile2")); err == nil {
		defer filez.CloseSilently(fd)
		testViper.Set(testExecutor.Cli.optionDockerRepo.Key, "namespace/repo")
		testViper.Set(testExecutor.Cli.optionDockerContext.Key, testDir)
		testViper.Set(testExecutor.Cli.optionDockerFile.Key, fd.Name())
		testParam := makeBuildParams(testExecutor, NewBuildOptions())
		assert.EqualValues(t, testDir, testParam.DockerContext)
		assert.EqualValues(t, fd.Name(), testParam.Dockerfile)
	}
}

func newBuildTaskPretendStub(flag *bool) docker.BuildTaskFactory {
	return func() *task.Task[docker.BuildParams] {
		return &task.Task[docker.BuildParams]{
			OnPrepare: func(params *docker.BuildParams, state *task.State) error {
				return nil
			},
			OnPretend: func(params *docker.BuildParams, state *task.State) error {
				*flag = true
				return nil
			},
		}
	}
}

func newBuildTaskCompleteCapture(captured *docker.BuildParams) docker.BuildTaskFactory {
	return func() *task.Task[docker.BuildParams] {
		return &task.Task[docker.BuildParams]{
			Name: "build_test",
			OnPrepare: func(params *docker.BuildParams, state *task.State) error {
				return nil
			},
			OnComplete: func(params *docker.BuildParams, state *task.State) error {
				*captured = *params
				return nil
			},
		}
	}
}

func newBuildTaskCompleteStub(flag *bool) docker.BuildTaskFactory {
	return func() *task.Task[docker.BuildParams] {
		return &task.Task[docker.BuildParams]{
			Name: "build_test",
			OnPrepare: func(params *docker.BuildParams, state *task.State) error {
				return nil
			},
			OnComplete: func(params *docker.BuildParams, state *task.State) error {
				*flag = true
				return nil
			},
		}
	}
}
