# cxcli test-case import

import test cases from a file or from Cloud Storage

```
cxcli test-case import [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
  -h, --help[=true|false]    help for import
  -i, --input string         Input file name (required unless --uri is set)
  -l, --location-id string   Dialogflow CX Location ID of the Project (required)
  -p, --project-id string    Dialogflow CX Project ID (required)
      --uri string           Cloud Storage URI to import from instead of the input file. Format: gs://<bucket-name>/<object-name> (optional)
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

