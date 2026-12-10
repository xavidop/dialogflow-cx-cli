# cxcli test-case export

export the test cases of an agent to a file or to Cloud Storage

```
cxcli test-case export [flags]
```

## Options

```
  -a, --agent-name string      Dialogflow CX Agent Name (required)
  -t, --export-format string   Export format type: blob or json. Default: blob (optional) (default "blob")
      --filter string          Filter of the test cases to export. Example: name = "<test case resource name>" OR tag = "#smoke" (optional)
  -h, --help[=true|false]      help for export
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
  -f, --output-file string     Output file name. Default: test-cases.blob (optional) (default "test-cases.blob")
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

* [cxcli test-case](/cmd/cxcli_test-case/)	 - Actions on test case commands

