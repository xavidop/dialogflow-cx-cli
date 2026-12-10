# cxcli session-entity-type update

update a session entity type from a file

## Synopsis

Update a session entity type from a JSON or YAML file.

The file describes the session entity type in the format of the Dialogflow CX API. Only the
fields set in the file are updated, unless --update-mask names the fields
to update. Use --update-mask to clear a field or to set it to its default
value (false, 0 or an empty text).

```
cxcli session-entity-type update [name] [flags]
```

## Options

```
  -a, --agent-name string     Dialogflow CX Agent Name (required)
      --environment string    Environment name (optional)
  -f, --file string           JSON or YAML file with the session entity type, in the format of the Dialogflow CX API. Use - to read the standard input (required)
  -h, --help[=true|false]     help for update
  -l, --location-id string    Dialogflow CX Location ID of the Project (required)
  -p, --project-id string     Dialogflow CX Project ID (required)
      --session-id string     Session ID (required)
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

* [cxcli session-entity-type](/cmd/cxcli_session-entity-type/)	 - Actions on session entity type commands

