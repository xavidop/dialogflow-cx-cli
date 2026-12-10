# cxcli transition-route-group update

update a transition route group from a file

## Synopsis

Update a transition route group from a JSON or YAML file.

The file describes the transition route group in the format of the Dialogflow CX API. Only the
fields set in the file are updated, unless --update-mask names the fields
to update. Use --update-mask to clear a field or to set it to its default
value (false, 0 or an empty text).

```
cxcli transition-route-group update [name] [flags]
```

## Options

```
  -a, --agent-name string     Dialogflow CX Agent Name (required)
  -f, --file string           JSON or YAML file with the transition route group, in the format of the Dialogflow CX API. Use - to read the standard input (required)
      --flow-name string      Flow name (optional)
  -h, --help[=true|false]     help for update
  -e, --locale string         Locale of the transition route group. Default: agent locale (optional)
  -l, --location-id string    Dialogflow CX Location ID of the Project (required)
  -p, --project-id string     Dialogflow CX Project ID (required)
  -m, --update-mask strings   Fields to update, comma separated. Example: display_name,description. Default: the fields set in the file (optional)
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

