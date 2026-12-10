# cxcli playbook-version create

create a playbook version from a file

## Synopsis

Create a playbook version from a JSON or YAML file.

The file describes the playbook version in the format of the Dialogflow CX API. When a
name is given, it replaces the display name set in the file.

```
cxcli playbook-version create [name] [flags]
```

## Options

```
  -a, --agent-name string      Dialogflow CX Agent Name (required)
  -f, --file string            JSON or YAML file with the playbook version, in the format of the Dialogflow CX API. Use - to read the standard input (required)
  -h, --help[=true|false]      help for create
  -l, --location-id string     Dialogflow CX Location ID of the Project (required)
      --playbook-name string   Playbook name (required)
  -p, --project-id string      Dialogflow CX Project ID (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli playbook-version](/cmd/cxcli_playbook-version/)	 - Actions on playbook version commands

