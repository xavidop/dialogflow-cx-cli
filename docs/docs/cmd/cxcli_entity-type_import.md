# cxcli entity-type import

import entity types from a file or from Cloud Storage

```
cxcli entity-type import [flags]
```

## Options

```
  -a, --agent-name string           Dialogflow CX Agent Name (required)
  -h, --help[=true|false]           help for import
  -i, --input string                Input file name (required unless --uri is set)
  -l, --location-id string          Dialogflow CX Location ID of the Project (required)
      --merge-option string         What to do when an imported entity type has the display name of an existing one. Possible values: replace, merge, rename, report-conflict or keep. Default: report-conflict (optional) (default "report-conflict")
  -p, --project-id string           Dialogflow CX Project ID (required)
      --target-entity-type string   Entity type to import the entities into. Only for files with a single entity type (optional)
      --uri string                  Cloud Storage URI to import from instead of the input file. Format: gs://<bucket-name>/<object-name> (optional)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli entity-type](/cmd/cxcli_entity-type/)	 - Actions on entity type commands

