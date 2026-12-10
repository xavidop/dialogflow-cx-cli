# cxcli flow-version load

load a flow version into the draft flow

```
cxcli flow-version load [name] [flags]
```

## Options

```
  -a, --agent-name string                             Dialogflow CX Agent Name (required)
      --allow-override-agent-resources[=true|false]   Overrides the agent level resources (intents, entity types and webhooks) with the ones of the version (optional)
  -h, --help[=true|false]                             help for load
  -l, --location-id string                            Dialogflow CX Location ID of the Project (required)
  -p, --project-id string                             Dialogflow CX Project ID (required)
  -s, --start-flow string                             Flow name the version belongs to (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli flow-version](/cmd/cxcli_flow-version/)	 - Actions on flow versions commands

