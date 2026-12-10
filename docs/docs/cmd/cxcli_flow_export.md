# cxcli flow export

export a flow to a file or to Cloud Storage

```
cxcli flow export [flow-name] [flags]
```

## Options

```
  -a, --agent-name string                       Dialogflow CX Agent Name (required)
  -h, --help[=true|false]                       help for export
      --include-referenced-flows[=true|false]   Export the flows referenced by this flow too (optional)
  -l, --location-id string                      Dialogflow CX Location ID of the Project (required)
  -f, --output-file string                      Output file name. Default: flow.blob (optional) (default "flow.blob")
  -p, --project-id string                       Dialogflow CX Project ID (required)
      --uri string                              Cloud Storage URI to export to instead of the output file. Format: gs://<bucket-name>/<object-name> (optional)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli flow](/cmd/cxcli_flow/)	 - Actions on flow commands

