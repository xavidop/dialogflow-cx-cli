# cxcli page delete

delete one or more pages

```
cxcli page delete [name]... [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
      --flow-name string     Flow name (required)
      --force[=true|false]   Forces to delete the page and the references to it (optional)
  -h, --help[=true|false]    help for delete
  -l, --location-id string   Dialogflow CX Location ID of the Project (required)
  -p, --project-id string    Dialogflow CX Project ID (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli page](/cmd/cxcli_page/)	 - Actions on page commands

