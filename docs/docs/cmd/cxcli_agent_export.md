# cxcli agent export

Executes an export for a specific agent

```
cxcli agent export [agent-name] [flags]
```

## Options

```
  -t, --export-format string   Export format type: json or blob. blob by default. Default: blob (optional) (default "blob")
  -h, --help[=true|false]      help for export
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
  -f, --output-file string     Output file name. Default: agent.blob (optional) (default "agent.blob")
  -p, --project-id string      Dialogflow CX Project ID (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli agent](/cmd/cxcli_agent/)	 - Actions on agent commands

