# cxcli page create

create a page from a file

## Synopsis

Create a page from a JSON or YAML file.

The file describes the page in the format of the Dialogflow CX API. When a
name is given, it replaces the display name set in the file.

```
cxcli page create [name] [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
  -f, --file string          JSON or YAML file with the page, in the format of the Dialogflow CX API. Use - to read the standard input (required)
      --flow-name string     Flow name (required)
  -h, --help[=true|false]    help for create
  -e, --locale string        Locale of the page. Default: agent locale (optional)
  -l, --location-id string   Dialogflow CX Location ID of the Project (required)
  -p, --project-id string    Dialogflow CX Project ID (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli page](/cmd/cxcli_page/)	 - Actions on page commands

