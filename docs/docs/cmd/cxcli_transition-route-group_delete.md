# cxcli transition-route-group delete

delete one or more transition route groups

```
cxcli transition-route-group delete [name]... [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
      --flow-name string     Flow name (optional)
      --force[=true|false]   Forces to delete the transition route group and the references to it (optional)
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

* [cxcli transition-route-group](/cmd/cxcli_transition-route-group/)	 - Actions on transition route group commands

