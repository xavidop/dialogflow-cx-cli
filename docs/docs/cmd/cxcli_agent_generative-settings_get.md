# cxcli agent generative-settings get

get the generative settings of an agent

```
cxcli agent generative-settings get [agent-name] [flags]
```

## Options

```
  -h, --help[=true|false]    help for get
  -e, --locale string        Locale of the generative settings. Default: agent locale (optional)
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

* [cxcli agent generative-settings](/cmd/cxcli_agent_generative-settings/)	 - Actions on the generative settings of an agent

