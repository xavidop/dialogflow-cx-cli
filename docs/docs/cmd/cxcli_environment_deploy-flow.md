# cxcli environment deploy-flow

deploy a flow version to an environment

```
cxcli environment deploy-flow [name] [flags]
```

## Options

```
  -a, --agent-name string     Dialogflow CX Agent Name (required)
      --flow-version string   Flow version name to deploy (required)
  -h, --help[=true|false]     help for deploy-flow
  -l, --location-id string    Dialogflow CX Location ID of the Project (required)
  -p, --project-id string     Dialogflow CX Project ID (required)
  -s, --start-flow string     Flow name the version belongs to (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli environment](/cmd/cxcli_environment/)	 - Actions on environment

