package cli

import (
	"path/filepath"
	"strings"

	"github.com/spf13/cast"

	"genaiz.com/genaiz/config"
	"genaiz.com/genaiz/schema"
	"genaiz.com/genaiz/task/broker"
	"genaiz.com/genaiz/task/shared"
)

var (
	Options = &cliOptions{
		Accounts: accountOptions{
			Legacy: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("legacy").
					WithUsage("short hand for specify the oldest supported prefix and version when authenticating").
					WithDefaultValue(cast.ToString(false))
			},
			NoBrowser: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-browser").
					WithUsage("prevents the shell from redirecting login urls to the system default browser").
					WithDefaultValue(cast.ToString(false))
			},
			Prefix: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("api-prefix").
					WithUsage("specifies the prefix for the api on the host, defaulting to the latest known deployment standard")
			},
			Refresh: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("refresh").
					WithShort("r").
					WithUsage("if an account is already logged in, force a new authentication").
					WithDefaultValue(cast.ToString(false))
			},
			Username: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("username").
					WithShort("u")
			},
			Version: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("api-version").
					WithUsage("specifies the version for the api on the host, ex: 1, 1.1, etc...").
					WithUsage("defaulting to the latest known deployment standard").
					WithValidator(config.Validation.VersionAbbr)
			},
		},
		Configs: configOptions{
			NoUpdate: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-update").
					WithDefaultValue(cast.ToString(false)).
					WithUsage("do not update local configuration values after successful completion of the command")
			},
			SolutionPath: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("solution-path").
					WithUsage("path of a folder containing a solution configuration file")
			},
			Type: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("config-type").
					WithUsage("sets the format of the configuration file created. Supported values are \"yaml\", \"toml\", \"json\" and \"none\"").
					WithValidator(config.AnyOfEnumerated(shared.ConfigTypes))
			},
		},
		DataLinks: dataLinkOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the datalinks")
				},
				AccountOnly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account-only").
						WithUsage("only lists account datalinks").
						WithDefaultValue(cast.ToString(false))
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the data link").
					WithValidator(config.Validation.Blob)
			},
			Handle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("handle").
					WithUsage("handle of the data link").
					WithValidator(config.Validation.Handle)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the data link").
					WithValidator(config.Validation.RequiredName)
			},
			NoValidation: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-validation").
					WithUsage("if true, the data link used will only be validated on publishing to the broker").
					WithDefaultValue(cast.ToString(false))
			},
			Oem: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("oem").
					WithUsage("oem of the data link").
					WithValidator(config.Validation.Oem)
			},
			PublishedVersion: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("new-version").
					WithUsage("assigned a new version to the published datalink").
					WithValidator(config.Validation.Version)
			},
			Sequence: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sequence").
					WithUsage("a sequence integer, usually for non-released datalinks").
					WithValidator(config.Validation.VersionNumber)
			},
			UserDefined: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("user-defined").
					WithUsage("user defined implies writing the configurations under the $HOME/.config/genaiz folder")
			},
			Version: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("version").
					WithUsage("version of the data link").
					WithValidator(config.Validation.Version)
			},
		},
		DataPorts: dataPortOptions{
			Desc: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithShort("d").
					WithUsage("description of the data port").
					WithValidator(config.Validation.Blob)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithShort("n").
					WithUsage("name of the data port").
					WithValidator(config.Validation.Name)
			},
		},
		DataSets: dataSetOptions{
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("set-description").
					WithUsage("description of the data set").
					WithValidator(config.Validation.Blob)
			},
			Destination: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("destination").
					WithShort("d").
					WithUsage("location of the file in the data set").
					WithValidator(config.Validation.FolderName)
			},
			Filename: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("filename").
					WithShort("f").
					WithUsage("name of the file at its destination, defaults to the provided path name")
			},
			Handle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("set-handle").
					WithUsage("handle of the data set").
					WithValidator(config.Validation.Handle)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("set-name").
					WithUsage("name of the data set").
					WithValidator(config.Validation.Name)
			},
			Overwrite: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("overwrite").
					WithShort("o").
					WithUsage("overwrites any existing files").
					WithDefaultValue(cast.ToString(false))
			},
		},
		Docker: dockerOptions{
			BuildArg: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.BuildArgs).
					WithParam("build-arg").
					WithUsage("specifies additional build arguments for the smart function build").
					WithValidator(config.Validation.EnvKeyValue)
			},
			ContainerName: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithShort("n").
					WithUsage("name of the container")
			},
			ContainerPrefix: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("prefix").
					WithShort("p").
					WithUsage("prefix used in container naming").
					WithUsage("container names will be suffixed with an increasing counter, based on the existing container list").
					WithValidator(config.Validation.Component).
					Optional(true)
			},
			ContextPath: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Context).
					WithParam("context").
					WithShort("c").
					WithUsage("Docker build context path, defaults to the work dir if not specified").
					WithDefaultGetter(func(ledger *config.Ledger) any {
						return ledger.WorkDir
					}).
					WithValidator(config.Validation.DirExists)
			},
			EnvFile: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("env-file").
					WithUsage("path of an environment file which will be supplied to the container when running a Smart Function").
					WithDefaultGetter(func(ledger *config.Ledger) any {
						return filepath.Join(ledger.WorkDir, ".env")
					})
			},
			EnvVar: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("env").
					WithShort("e").
					WithUsage("environment variables can be specified with a KEY=VALUE list or repeated options").
					WithValidator(config.Validation.EnvKeyPairs)
			},
			FilePath: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.File).
					WithParam("file").
					WithShort("f").
					WithUsage("Docker file used to build, defaults to Dockerfile in the current work dir").
					WithDefaultGetter(func(ledger *config.Ledger) any {
						return filepath.Join(ledger.WorkDir, "Dockerfile")
					}).
					WithValidator(config.Validation.FileExists)
			},
			Image: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("image").
					WithUsage("reference to an image by repository with a version tag or no tag").
					WithUsage("by default the smart function built will be used, and there is no need to specify the image")
			},
			Label: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Label).
					WithParam("label").
					WithUsage("enables labelling, creating a supplementary image layer to hold metadata used with --prune to remove dangling images").
					WithDefaultValue(cast.ToString(false))
			},
			Legacy: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.LegacyBuilder).
					WithParam("legacy-builder").
					WithUsage("enables legacy building using the Moby library instead of the Docker Buildx plugin").
					WithDefaultValue(cast.ToString(false))
			},
			NoCache: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.NoCache).
					WithParam("no-cache").
					WithUsage("disables caching of some build layers").
					WithDefaultValue(cast.ToString(false))
			},
			Platform: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Platform).
					WithParam("platform").
					WithUsage("specifies the build platform of the image").
					WithDefaultValue("linux/amd64")
			},
			Preserve: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("preserve").
					WithUsage("preserves the container after it exits").
					WithDefaultValue(cast.ToString(false))
			},
			Prune: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Prune).
					WithParam("prune").
					WithUsage("enables pruning, removing dangling images for the same repository built, this requires --label to work").
					WithDefaultValue(cast.ToString(false))
			},
			Replace: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Start.Replace).
					WithParam("replace").
					WithShort("r").
					WithUsage("removes any previous containers before creating a new one").
					WithDefaultValue(cast.ToString(false))
			},
			Repository: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Repository).
					WithParam("repository").
					WithUsage("repository of the smart function image locally, defaults to the work dir name").
					WithValidator(config.Validation.Repository)
			},
			Secret: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Secrets).
					WithParam("secret").
					WithUsage("specifies secret sources or environment variables to use on the docker build")
			},
			Version: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Build.Version).
					WithParam("version").
					WithShort("v").
					WithUsage("build version of the smart image").
					WithDefaultValue("latest")
			},
		},
		Functions: functionOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the Smart Function")
				},
			},
			Arches: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("arch").
					WithUsage("a list of architectures supported by the function. Supported: x86, x86_64, arm and arm64").
					WithValidator(config.AllFromEnumerated(shared.ArchTypes))
			},
			Handle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("handle").
					WithUsage("uniquely identifies the function for its publishing oem").
					WithValidator(config.Validation.Handle)
			},
			MountInput: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("mount-in").
					WithUsage("path of the input files folder").
					WithValidator(config.Validation.DirExists).
					Optional(true)
			},
			MountLog: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("mount-log").
					WithUsage("path of the log files folder").
					WithValidator(config.Validation.DirCreated).
					Optional(true)
			},
			MountOutput: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("mount-out").
					WithUsage("path of the output files folder").
					WithValidator(config.Validation.DirCreated).
					Optional(true)
			},
			MountVar: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("mount-var").
					WithUsage("path of the var files folder").
					WithValidator(config.Validation.DirCreated).
					Optional(true)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithShort("n").
					WithUsage("display name of the function to create").
					WithValidator(config.Validation.Name)
			},
			NoPropSync: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-prop-sync").
					WithUsage("disables property specification sync when creating a container").
					WithDefaultValue(cast.ToString(false))
			},
			Oem: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("oem").
					WithUsage("uniquely identifies the publisher of the function").
					WithValidator(config.Validation.Oem)
			},
			Rebuild: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("rebuild").
					WithDefaultValue(cast.ToString(false)).
					WithUsage("forces a rebuild of the smart function before completing the command")
			},
			Recipe: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("recipe").
					WithShort("r").
					WithUsage("name of a recipe to use as base for the function")
			},
			Type: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("type").
					WithShort("t").
					WithDefaultValue("function").
					WithUsage("type of smart function to create, only \"connector\", \"function\" or \"trigger\" are supported").
					WithValidator(config.AnyOfEnumerated(shared.FunctionTypes))
			},
			Version: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("version").
					WithShort("v").
					WithUsage("initial version to use for the smart function").
					WithValidator(config.Validation.Version)
			},
		},
		Lockers: lockerOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the link associated with the locker sources and stores")
				},
			},
			Overwrite: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("overwrite").
					WithShort("o").
					WithUsage("overwrite any existing locker file if it exists").
					WithDefaultValue(cast.ToString(false))
			},
			Path: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("path").
					WithShort("p").
					WithUsage("the path to the locker file, by default: $HOME/.config/genaiz/locker.bin").
					WithDefaultGetter(func(ledger *config.Ledger) any {
						return filepath.Join(ledger.UserPath, "locker.bin")
					})
			},
			Update: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("update").
					WithShort("u").
					WithUsage("if the locker already exists, change the password to open it").
					WithDefaultValue(cast.ToString(false))
			},
		},
		Modes: modeOptions{
			Interactive: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("it").
					WithUsage("specify smart function value through input questions").
					WithDefaultValue(cast.ToString(false))
			},
		},
		Printer: printOptions{
			JsonPrinter: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("json").
					WithUsage("print results as a json object").
					WithDefaultValue(cast.ToString(false))
			},
		},
		Proxies: proxyOptions{
			Inactive: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("inactive").
					WithUsage("sets whether the proxy is active or not").
					WithDefaultValue(cast.ToString(false))
			},
			Tcp: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("tcp").
					WithUsage("sets the tcp flag for the proxy")
			},
			Udp: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("udp").
					WithUsage("sets the udp flag for the proxy").
					WithDefaultValue(cast.ToString(false))
			},
		},
		PropSpecs: propSpecsOptions{
			DefaultValue: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("default-value").
					WithUsage("a default value to use when the property is not provided")
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("a description of what the property is").
					WithValidator(config.Validation.Blob)
			},
			EnumAddValue: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("add-enum-value").
					WithUsage("adds an enum value to the existing set of valid values").
					WithValidator(config.Validation.PropEnum)
			},
			EnumRemoveValue: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("rm-enum-value").
					WithUsage("removes an enum value from the existing set of valid values")
				// No-need to validate, unsuccessful removals should be Warnings, regardless of validity
			},
			EnumValue: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("enum-value").
					WithUsage("specifies a value for the set of valid values on enum properties").
					WithValidator(config.Validation.PropEnum)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("the name of the property, as human-readable text")
			},
			Secret: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("secret").
					WithUsage("the property will be defined amongst the secret specifications, which can not have a default value").
					WithDefaultValue(cast.ToString(false))
			},
			Type: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("type").
					WithUsage("the type of the property").
					WithUsage("only string, int, double, bool and enum are valid").
					WithValidator(config.AnyOfEnumerated(broker.PropSpecTypes))
			},
		},
		Runs: runOptions{
			listOptions: listOptions{
				DateMonthly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("monthly").
						WithUsage("filters the result sets for runs created this month").
						WithDefaultValue(cast.ToString(false))
				},
				DateToday: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("today").
						WithUsage("filters the result sets for runs created today").
						WithDefaultValue(cast.ToString(false))
				},
				DateWeekly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("weekly").
						WithUsage("filters the result sets for runs created this week").
						WithDefaultValue(cast.ToString(false))
				},
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the run, defaults to a generated timestamp name if not specified")
			},
		},
		Solutions: solutionOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the solutions")
				},
				AccountOnly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account-only").
						WithUsage("only lists account solutions").
						WithDefaultValue(cast.ToString(false))
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the solution").
					WithValidator(config.Validation.Blob)
			},
			FunctionArches: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Arches).
					WithValidator(config.AllFromEnumerated(shared.ArchTypes))
			},
			FunctionDesc: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Description).
					WithValidator(config.Validation.Blob)
			},
			FunctionHandle: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Handle).
					WithValidator(config.Validation.Handle)
			},
			FunctionName: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Name).
					WithValidator(config.Validation.Name)
			},
			FunctionOem: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Oem).
					WithValidator(config.Validation.Oem)
			},
			FunctionType: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Type).
					WithDefaultValue(shared.FunctionTypeFunction).
					WithValidator(config.AnyOfEnumerated(shared.FunctionTypes))
			},
			FunctionVersion: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Function.Publish.Version).
					WithValidator(config.Validation.Version)
			},
			Handle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("handle").
					WithUsage("handle of the solution").
					WithValidator(config.Validation.Handle)
			},
			LogFormat: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Solution.Log.Format).
					WithParam("log-format").
					WithUsage("log format as supported by Logrus. Also supports \"json\" for structured logging").
					WithDefaultValue("[%time%|%lvl%] %msg%")
			},
			LogLevel: func() OptionBuilder {
				return NewOptionBuilder().
					WithKeys(&schema.Genaiz.Solution.Log.Level).
					WithParam("log-level").
					WithUsage("log level for controlling logging details").
					WithUsage("Supported case insensitive values: debug, d, error e, info, i, quiet q, trace t, warning and w").
					WithDefaultValue("quiet")
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithShort("n").
					WithUsage("name of the solution").
					WithValidator(config.Validation.RequiredName)
			},
			Oem: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("oem").
					WithUsage("oem of the solution")
			},
			Version: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("version").
					WithUsage("version of the solution").
					WithDefaultValue("1.0.0")
			},
			WorkflowDesc: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("workflow-desc").
					WithUsage("description of the default workflow").
					WithDefaultValue("default workflow").
					WithValidator(config.Validation.Blob)
			},
			WorkflowHandle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("workflow-handle").
					WithUsage("handle of the default workflow").
					WithDefaultValue("default").
					WithValidator(config.Validation.Handle)
			},
			WorkflowName: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("workflow-name").
					WithUsage("name of the default workflow").
					WithDefaultValue("Default Workflow").
					WithValidator(config.Validation.RequiredName)
			},
		},
		Sources: sourceOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the data sources")
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the data source").
					WithValidator(config.Validation.Blob)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the data source").
					WithValidator(config.Validation.RequiredName)
			},
			Visibility: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("visibility").
					WithUsage("who can use the data source, private data sources can only be viewed by their owners").
					WithUsage("supported values are PRIVATE and ORGANIZATION").
					WithValidator(config.AnyOfEnumerated(broker.Visibilities))
			},
		},
		Stores: storeOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the data stores")
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the data store").
					WithValidator(config.Validation.Blob)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the data store").
					WithValidator(config.Validation.RequiredName)
			},
			Visibility: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("visibility").
					WithUsage("who can use the data store, private data stores can only be viewed by their owners").
					WithUsage("supported values are PRIVATE and ORGANIZATION").
					WithValidator(config.AnyOfEnumerated(broker.Visibilities))
			},
		},
		Workflows: workflowOptions{
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the solution workflows")
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the workflow node").
					WithValidator(config.Validation.Blob)
			},
			Handle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("handle").
					WithUsage("handle of the workflow").
					WithValidator(config.Validation.Handle)
			},
			Name: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the workflow node").
					WithValidator(config.Validation.Name)
			},
			NoLinkValidation: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-validation").
					WithUsage("instructs the command to skip validation of link handles and ports").
					WithDefaultValue(cast.ToString(false))
			},
			NoPropSync: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-prop-sync").
					WithUsage("disables property specification sync when creating a container").
					WithDefaultValue(cast.ToString(false))
			},
			NoPropValidation: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("no-validation").
					WithUsage("instructs the command to skip prop spec validation of workflow properties").
					WithDefaultValue(cast.ToString(false))
			},
			SfHandle: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sf-handle").
					WithUsage("handle of the node smart function").
					WithValidator(config.Validation.Handle)
			},
			SfOem: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sf-oem").
					WithUsage("oem of the node smart function").
					WithValidator(config.Validation.Oem)
			},
			SfSequence: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sf-seq").
					WithUsage("sequence number of the node smart function").
					WithValidator(config.Validation.VersionNumber)
			},
			SfSerialized: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sf").
					WithUsage("serialized string of the smart function, the individual options have precedence")
			},
			SfVersion: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("sf-version").
					WithUsage("version of the node smart function").
					WithValidator(config.Validation.Version)
			},
		},
		Workspaces: workspaceOptions{
			listOptions: listOptions{
				DateMonthly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("monthly").
						WithUsage("filters the result sets for workspaces created this month").
						WithDefaultValue(cast.ToString(false))
				},
				DateToday: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("today").
						WithUsage("filters the result sets for workspaces created today").
						WithDefaultValue(cast.ToString(false))
				},
				DateWeekly: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("weekly").
						WithUsage("filters the result sets for workspaces created this week").
						WithDefaultValue(cast.ToString(false))
				},
			},
			mgmtOptions: mgmtOptions{
				Account: func() OptionBuilder {
					return NewOptionBuilder().
						WithParam("account").
						WithUsage("account managing the workspace")
				},
			},
			Description: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the workspace").
					WithValidator(config.Validation.Blob)
			},
			FlowDescription: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("description").
					WithUsage("description of the workspace flow").
					WithValidator(config.Validation.Blob)
			},
			FlowName: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("name").
					WithUsage("name of the workspace flow").
					WithValidator(config.Validation.Name)
			},
			FlowReadyOnly: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("ready-only").
					WithUsage("only consider workspace flows that are ready for execution").
					WithDefaultValue(cast.ToString(false))
			},
			OwnerOnly: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("owner-only").
					WithUsage("only show workspaces owned by the user logged in").
					WithDefaultValue(cast.ToString(false))
			},
			RcEnabled: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("rc-enabled").
					WithUsage("allows usage of workflows from solutions that are release candidates").
					WithDefaultValue(cast.ToString(true))
			},
			Visibility: func() OptionBuilder {
				return NewOptionBuilder().
					WithParam("visibility").
					WithUsage("who can use the workspace, private workspaces can only be viewed by their owners").
					WithUsage("supported values are PRIVATE and ORGANIZATION").
					WithValidator(config.AnyOfEnumerated(broker.Visibilities))
			},
		},
	}
)

type accountOptions struct {
	Legacy    func() OptionBuilder
	NoBrowser func() OptionBuilder
	Prefix    func() OptionBuilder
	Refresh   func() OptionBuilder
	Username  func() OptionBuilder
	Version   func() OptionBuilder
}

type cliOptions struct {
	Accounts   accountOptions
	Configs    configOptions
	DataLinks  dataLinkOptions
	DataPorts  dataPortOptions
	DataSets   dataSetOptions
	Docker     dockerOptions
	Functions  functionOptions
	Lockers    lockerOptions
	Modes      modeOptions
	Printer    printOptions
	Proxies    proxyOptions
	PropSpecs  propSpecsOptions
	Runs       runOptions
	Solutions  solutionOptions
	Sources    sourceOptions
	Stores     storeOptions
	Workflows  workflowOptions
	Workspaces workspaceOptions
}

type configOptions struct {
	NoUpdate     func() OptionBuilder
	SolutionPath func() OptionBuilder
	Type         func() OptionBuilder
}

type dataLinkOptions struct {
	mgmtOptions
	Description      func() OptionBuilder
	Handle           func() OptionBuilder
	Name             func() OptionBuilder
	NoValidation     func() OptionBuilder
	Oem              func() OptionBuilder
	PublishedVersion func() OptionBuilder
	Sequence         func() OptionBuilder
	UserDefined      func() OptionBuilder
	Version          func() OptionBuilder
}

type dataPortOptions struct {
	Desc func() OptionBuilder
	Name func() OptionBuilder
}

type dataSetOptions struct {
	Description func() OptionBuilder
	Destination func() OptionBuilder
	Filename    func() OptionBuilder
	Handle      func() OptionBuilder
	Name        func() OptionBuilder
	Overwrite   func() OptionBuilder
}

type dockerOptions struct {
	BuildArg        func() OptionBuilder
	ContainerName   func() OptionBuilder
	ContainerPrefix func() OptionBuilder
	ContextPath     func() OptionBuilder
	EnvFile         func() OptionBuilder
	EnvVar          func() OptionBuilder
	FilePath        func() OptionBuilder
	Image           func() OptionBuilder
	Label           func() OptionBuilder
	Legacy          func() OptionBuilder
	NoCache         func() OptionBuilder
	Platform        func() OptionBuilder
	Preserve        func() OptionBuilder
	Prune           func() OptionBuilder
	Replace         func() OptionBuilder
	Repository      func() OptionBuilder
	Secret          func() OptionBuilder
	Version         func() OptionBuilder
}

type functionOptions struct {
	mgmtOptions
	Arches      func() OptionBuilder
	Handle      func() OptionBuilder
	MountInput  func() OptionBuilder
	MountLog    func() OptionBuilder
	MountOutput func() OptionBuilder
	MountVar    func() OptionBuilder
	Name        func() OptionBuilder
	NoPropSync  func() OptionBuilder
	Oem         func() OptionBuilder
	Rebuild     func() OptionBuilder
	Recipe      func() OptionBuilder
	Type        func() OptionBuilder
	Version     func() OptionBuilder
}

type listOptions struct {
	DateMonthly func() OptionBuilder
	DateToday   func() OptionBuilder
	DateWeekly  func() OptionBuilder
}

type lockerOptions struct {
	mgmtOptions
	Overwrite func() OptionBuilder
	Path      func() OptionBuilder
	Update    func() OptionBuilder
}

type mgmtOptions struct {
	Account     func() OptionBuilder
	AccountOnly func() OptionBuilder
}

type modeOptions struct {
	Interactive func() OptionBuilder
}

type printOptions struct {
	JsonPrinter func() OptionBuilder
}

type propSpecsOptions struct {
	DefaultValue    func() OptionBuilder
	Description     func() OptionBuilder
	EnumAddValue    func() OptionBuilder
	EnumRemoveValue func() OptionBuilder
	EnumValue       func() OptionBuilder
	Name            func() OptionBuilder
	Secret          func() OptionBuilder
	Type            func() OptionBuilder
}

type proxyOptions struct {
	Inactive func() OptionBuilder
	Tcp      func() OptionBuilder
	Udp      func() OptionBuilder
}

type runOptions struct {
	listOptions
	Name func() OptionBuilder
}

type solutionOptions struct {
	mgmtOptions
	Description     func() OptionBuilder
	FunctionArches  func() OptionBuilder
	FunctionDesc    func() OptionBuilder
	FunctionHandle  func() OptionBuilder
	FunctionName    func() OptionBuilder
	FunctionOem     func() OptionBuilder
	FunctionType    func() OptionBuilder
	FunctionVersion func() OptionBuilder
	Handle          func() OptionBuilder
	LogFormat       func() OptionBuilder
	LogLevel        func() OptionBuilder
	Name            func() OptionBuilder
	Oem             func() OptionBuilder
	Version         func() OptionBuilder
	WorkflowDesc    func() OptionBuilder
	WorkflowHandle  func() OptionBuilder
	WorkflowName    func() OptionBuilder
}

type sourceOptions struct {
	mgmtOptions
	Description func() OptionBuilder
	Name        func() OptionBuilder
	Visibility  func() OptionBuilder
}

type storeOptions struct {
	mgmtOptions
	Description func() OptionBuilder
	Name        func() OptionBuilder
	Visibility  func() OptionBuilder
}

type workflowOptions struct {
	mgmtOptions
	Description      func() OptionBuilder
	Handle           func() OptionBuilder
	Name             func() OptionBuilder
	NoLinkValidation func() OptionBuilder
	NoPropValidation func() OptionBuilder
	NoPropSync       func() OptionBuilder
	SfHandle         func() OptionBuilder
	SfOem            func() OptionBuilder
	SfSequence       func() OptionBuilder
	SfSerialized     func() OptionBuilder
	SfVersion        func() OptionBuilder
}

type workspaceOptions struct {
	listOptions
	mgmtOptions
	Description     func() OptionBuilder
	FlowDescription func() OptionBuilder
	FlowName        func() OptionBuilder
	FlowReadyOnly   func() OptionBuilder
	OwnerOnly       func() OptionBuilder
	RcEnabled       func() OptionBuilder
	Visibility      func() OptionBuilder
}

// OptionBuilder provides a way to build options according to a parent template held statically by the cli package
type OptionBuilder interface {
	// BuildOption builds a generic option with a value type that will be managed outside any config.Ledger
	BuildOption() *config.Option

	// BuildBoolOption builds a boolean type option
	BuildBoolOption() *config.BoolOption

	// BuildListOption builds a list of string type option
	BuildListOption() *config.ListOption

	// BuildStringOption builds a string type option
	BuildStringOption() *config.StringOption

	// Optional will wrap any validator with a rule granting validated status on empty values
	Optional(optional bool) OptionBuilder

	// Validated allows an existing option with a validator to ignore any validator configured
	Validated(validated bool) OptionBuilder

	// WithDefaultGetter will set the provided config.Ledger visitor to retrieve a default value for the option
	WithDefaultGetter(func(*config.Ledger) any) OptionBuilder

	// WithDefaultSetter will set the provided config.Ledger visitor to set a default value for the option when config.Ledger InitDefaults is called
	WithDefaultSetter(func(*config.Ledger) any) OptionBuilder

	// WithDefaultValue will set the default value of an option the provided static string value. For config.BoolOption, the value will be cast to bool
	WithDefaultValue(string) OptionBuilder

	// WithKeys will set a keys specification from schema.Keys, providing environment variables, configuration key paths and aliases
	WithKeys(*schema.Keys) OptionBuilder

	// WithParam allows configuration of the option's long flag name
	WithParam(string) OptionBuilder

	// WithShort allows configuration of the options's flag single letter alias
	WithShort(string) OptionBuilder

	// WithUsage allows configuration of the options's description for when --help is invoked
	WithUsage(string) OptionBuilder

	// WithValidator ensures the option will be validated when the config.Ledger retrieves its value
	WithValidator(config.Validates) OptionBuilder
}

type optionBuilder struct {
	defaultGetter func(*config.Ledger) any
	defaultSetter func(*config.Ledger) any
	defaultValue  string
	keys          *schema.Keys
	optional      bool
	param         string
	short         string
	usages        []string
	validated     bool
	validator     config.Validates
}

func (ob *optionBuilder) BuildOption() *config.Option {
	var optionValidator config.Validates
	var optionKey, optionEnv string
	var optionPseudonyms []string

	if ob.keys != nil {
		optionKey = ob.keys.Doc
		optionEnv = ob.keys.Env
		optionPseudonyms = ob.keys.Pseudonyms
	}

	if ob.validated && ob.validator != nil {
		optionValidator = ob.validator

		if ob.optional {
			optionValidator = config.Optionally(optionValidator)
		}
	}

	return &config.Option{
		Key:           optionKey,
		Env:           optionEnv,
		Param:         ob.param,
		Short:         ob.short,
		Usage:         strings.Join(ob.usages, ", "),
		Pseudonyms:    optionPseudonyms,
		Validator:     optionValidator,
		DefaultGetter: ob.defaultGetter,
		DefaultSetter: ob.defaultSetter,
		DefaultValue:  ob.defaultValue,
	}
}

func (ob *optionBuilder) BuildBoolOption() *config.BoolOption {
	return &config.BoolOption{
		Option: *ob.BuildOption(),
	}
}

func (ob *optionBuilder) BuildListOption() *config.ListOption {
	return &config.ListOption{
		Option: *ob.BuildOption(),
	}
}

func (ob *optionBuilder) BuildStringOption() *config.StringOption {
	return &config.StringOption{
		Option: *ob.BuildOption(),
	}
}

func (ob *optionBuilder) Optional(optional bool) OptionBuilder {
	ob.optional = optional
	return ob
}

func (ob *optionBuilder) Validated(validated bool) OptionBuilder {
	ob.validated = validated
	return ob
}

func (ob *optionBuilder) WithDefaultGetter(defaultGetter func(*config.Ledger) any) OptionBuilder {
	ob.defaultGetter = defaultGetter
	return ob
}

func (ob *optionBuilder) WithDefaultSetter(defaultSetter func(*config.Ledger) any) OptionBuilder {
	ob.defaultSetter = defaultSetter
	return ob
}

func (ob *optionBuilder) WithDefaultValue(defaultValue string) OptionBuilder {
	ob.defaultValue = defaultValue
	return ob
}

func (ob *optionBuilder) WithKeys(keys *schema.Keys) OptionBuilder {
	ob.keys = keys
	return ob
}

func (ob *optionBuilder) WithParam(param string) OptionBuilder {
	ob.param = param
	return ob
}

func (ob *optionBuilder) WithShort(short string) OptionBuilder {
	ob.short = short
	return ob
}

func (ob *optionBuilder) WithUsage(usage string) OptionBuilder {
	ob.usages = append(ob.usages, usage)
	return ob
}

func (ob *optionBuilder) WithValidator(validator config.Validates) OptionBuilder {
	ob.validator = validator
	ob.validated = true
	return ob
}

func NewOptionBuilder() OptionBuilder {
	return &optionBuilder{}
}
