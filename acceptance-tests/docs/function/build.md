## Function Build

```
genaiz sf build --context|-c=PATH --file|-f=FILE \
  --repository=LOCAL --version|-v=VERSION \
  --build-arg=MY_ARG=value --build-arg=MY_ARG_2=value2 \
  --secret=id:myId[,src|env=PATH|ENV_VAR] \
  --platform=PLATFORM \
  --label --legacy-builder --no-cache --prune
 ```

Build executes a single build task which may or may not use the docker-cli executable to complete the command. Build
will use the legacy Moby compiled in build instruction, using `dockerd` if it can not locate a docker command on the
user's PATH. Otherwise, it will invoke `docker build` as a child process.

A successful command should print a summary of the image, created with its tag, short id and size. The id printed should
be referenced under the [list](list.md) command with matching size and tag.

### context

Context is used in a very broad manner by sf commands that will seek to establish the **build context** for `Docker` API
calls. It is also used to infer where the `Genaiz.yaml` would be, which can lead to some confusion. (see the --config
option, to split both paths)

* if there is no context specified the build command assumes it is established as the current working dir.
* the context is passed to the docker build command or the `dockerd` build endpoint to match the Dockerfile's build
  context, it doesn't necessarily imply the same folder as the [file](#file) param.
* if the resolved context does not correspond to an existing folder, the command will return an error with the key of
  the field and the invalid value; `Error: value [...] for option [function.build.context] is invalid`

### file

* if there is no file specified the build command assumes it is looking for a Dockerfile under the specified context.
* if the command can not find the resolved file, it will return as error of the form:
  `Error: value [...] for option [function.build.file] is invalid`

### repository

Repository can be used to change the local `namespace/repository` of the built image. It will not affect
the [publish](publish.md) command, which will still use `oem/handle:version`. The [list](list.md) command uses the same
parameter of filter images built.

* if repository is not specified, a default value will be composed with the current working direction:
  `parent/current:version`
* if the resolved is not a valid string matching a valid repository string (
  see [repository validity](index.md#repository)), the command will return an error with the key of the field and the
  invalid value; `Error: value [...] for option [function.build.repository] is invalid`

### version

* if version is not specified, `latest` will be used by default.
* the build version is not the same as the published version, in normal circumstances the version will always be
  `latest`, but since smart functions can be branched in source repositories, the option can be updated with
  the [init](init.md) command to say `<branch>-latest`
* note that the version string used for build is not validated against the SemVer format

### build-arg

Build arguments to add to the `docker buildx` command. These can be expanded from environment variables on the option line or from the Genaiz.yaml 

* if a build argument is not formatted with MY_ARG=value, the command will return an error: `Error: value [...] for option [function.build.buildarg] is invalid`
* if the value of a build arg is prefixed with `$`, the command will try to expand it from the shell environment. If no value exist for the specified name, the command will return an error: `Error: value [...] is not a known environment key`

> [!IMPORTANT]
> Currently, build-arg as an option is only taken by the build command. If you want the argument to stick on [run](run.md), [start](start.md) or [test](test.md), you need to use a key under Genaiz.yaml or the environment variable `SF_BUILD_BUILDARGS` with a space-delimited list of values.

### secret

Secret makes a path or an environment variable available to a build with the guarantee that the file or environment variable will not be written to any Docker image layer. It uses a feature from Buildkit, and can not be used with the legacy build endpoint of `dockerd`

* if a secret is not formatted with `id=STRING[,src|env=STRING]`, the command will return an error: `Error: value [...] for option [function.build.secret] is invalid`
* if `env=VAR` is used with a variable that is not available from the environment, the command will return an error: `Error: variable [...] is not set`
* if `src=PATH` is used with a path that does not exist, or is unreadable, the command will return an error: `Error: path [...] is not readable`
* if [legacy-builder](#legacy-builder) is invoked with secret definitions, the command will fail with an error: `Error: legacy builds do not support secret definitions`

> [!IMPORTANT]
> Currently, secret as an option is only taken by the build command. If you want the secret to stick on [run](run.md), [start](start.md) or [test](test.md), you need to use a key under Genaiz.yaml or the environment variable `SF_BUILD_SECRETS` with a space-delimited list of values if necessary.

### platform

Platform is typically managed by the Broker and the Orchestration available to an account. A build will always need to
specify a platform for the provisioning of an image to be aware of which Orchestration Agents can run the Smart
Function.

* if platform is not specified, the build will use `linux/amd64` by default.
* the build command will honor the original DOCKER_DEFAULT_PLATFORM environment variable if platform is not specified
* if the platform is not valid, currently it returns an error message from the `docker buildx` command

> [!NOTE]
> At this point, the platform metadata is not validated by the Broker, but still needs to match the deployment
> environment

### label

* label instructs the build command to add a docker label to the image built with the same value as
  the [repository](#repository) value.
* labels are used by the [prune](#prune) option to remove previously built dangling images with the same label value.

### legacy-builder

* legacy-builder instructs the build command to use the legacy build endpoint of `dockerd` to create the image. This can
  be useful in cases where the `docker` command is not available or in cases where Buildkit is not compatible with the
  user's platform (Windows)
* by default, the build command will look up the users' PATH to locate `docker`. If it's not located, the legacy-builder
  will be used.

### no-cache

* no-cache is an option passed to the docker builder. It instructs the builder to try avoiding caching Dockerfile
  statements which can have a serious effect if the file retrieves binaries, or libraries, with single tags, like
  `latest`, or without versions relying on the default.
* no-cache used with [prune](#prune) instructs the build command to prune all intermediary built artifacts. The default
  behavior is to prune only since 12h

### prune

* prune instructs the build command to remove all dangling images with the same [label](#label) as
  the [repository](#repository) value.
* if using prune without the legacy builder, it will also try to remove all intermediary build artifacts passed 12h of
  lifetime. If used with [no-cache](#no-cache), it removes all artifacts.
