# cxcli flow import

import a flow from a file or from Cloud Storage

```
cxcli flow import [flags]
```

## Options

```
  -a, --agent-name string      Dialogflow CX Agent Name (required)
  -h, --help[=true|false]      help for import
      --import-option string   What to do with the settings of the flow that the agent does not support, for example a custom NLU. Possible values: keep (the import fails) or fallback (the default settings are used). Default: keep (optional)
  -i, --input string           Input file name (required unless --uri is set)
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
  -p, --project-id string      Dialogflow CX Project ID (required)
      --uri string             Cloud Storage URI to import from instead of the input file. Format: gs://<bucket-name>/<object-name> (optional)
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

