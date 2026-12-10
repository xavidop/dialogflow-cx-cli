# cxcli flow-version compare

compare two versions of a flow

## Synopsis

Compare two versions of a flow.

The version name "draft" stands for the draft of the flow.

```
cxcli flow-version compare [base-version] [target-version] [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
  -h, --help[=true|false]    help for compare
  -e, --locale string        Locale of the flow. Default: agent locale (optional)
  -l, --location-id string   Dialogflow CX Location ID of the Project (required)
  -p, --project-id string    Dialogflow CX Project ID (required)
  -s, --start-flow string    Flow name the version belongs to (required)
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

