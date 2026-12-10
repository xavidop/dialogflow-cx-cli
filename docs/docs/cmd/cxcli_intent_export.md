# cxcli intent export

export intents to a file or to Cloud Storage

## Synopsis

Export intents to a file or to Cloud Storage.

Without intent names, every intent of the agent is exported.

```
cxcli intent export [intent-name]... [flags]
```

## Options

```
  -a, --agent-name string      Dialogflow CX Agent Name (required)
  -t, --export-format string   Export format type: blob, json or csv. Default: blob (optional) (default "blob")
  -h, --help[=true|false]      help for export
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
  -f, --output-file string     Output file name. Default: intents.blob (optional) (default "intents.blob")
  -p, --project-id string      Dialogflow CX Project ID (required)
      --uri string             Cloud Storage URI to export to instead of the output file. Format: gs://<bucket-name>/<object-name> (optional)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli intent](/cmd/cxcli_intent/)	 - Actions on intent commands

