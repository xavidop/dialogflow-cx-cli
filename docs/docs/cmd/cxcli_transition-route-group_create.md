# cxcli transition-route-group create

create a transition route group from a file

## Synopsis

Create a transition route group from a JSON or YAML file.

The file describes the transition route group in the format of the Dialogflow CX API. When a
name is given, it replaces the display name set in the file.

```
cxcli transition-route-group create [name] [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
  -f, --file string          JSON or YAML file with the transition route group, in the format of the Dialogflow CX API. Use - to read the standard input (required)
      --flow-name string     Flow name (optional)
  -h, --help[=true|false]    help for create
  -e, --locale string        Locale of the transition route group. Default: agent locale (optional)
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

