# cxcli tool-version delete

delete one or more tool versions

```
cxcli tool-version delete [name]... [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
      --force[=true|false]   Forces to delete the tool version and the references to it (optional)
  -h, --help[=true|false]    help for delete
  -l, --location-id string   Dialogflow CX Location ID of the Project (required)
  -p, --project-id string    Dialogflow CX Project ID (required)
      --tool-name string     Tool name (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli tool-version](/cmd/cxcli_tool-version/)	 - Actions on tool version commands

