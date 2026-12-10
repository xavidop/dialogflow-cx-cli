# cxcli agent validation-result

show the latest validation result of an agent

```
cxcli agent validation-result [agent-name] [flags]
```

## Options

```
  -h, --help[=true|false]    help for validation-result
  -e, --locale string        Locale of the validation messages. Default: agent locale (optional)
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

* [cxcli agent](/cmd/cxcli_agent/)	 - Actions on agent commands

