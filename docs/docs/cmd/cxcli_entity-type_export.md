# cxcli entity-type export

export entity types to a file or to Cloud Storage

## Synopsis

Export entity types to a file or to Cloud Storage.

Without entity type names, every entity type of the agent is exported.

```
cxcli entity-type export [entity-type-name]... [flags]
```

## Options

```
  -a, --agent-name string      Dialogflow CX Agent Name (required)
  -t, --export-format string   Export format type: blob or json. Default: blob (optional) (default "blob")
  -h, --help[=true|false]      help for export
  -e, --locale string          Locale of the entity types. Default: agent locale (optional)
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
  -f, --output-file string     Output file name. Default: entity-types.blob (optional) (default "entity-types.blob")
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

* [cxcli entity-type](/cmd/cxcli_entity-type/)	 - Actions on entity type commands

