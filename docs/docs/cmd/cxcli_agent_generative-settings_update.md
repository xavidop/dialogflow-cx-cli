# cxcli agent generative-settings update

update the generative settings of an agent from a file

## Synopsis

Update the generative settings of an agent from a JSON or YAML file.

The file describes the generative settings in the format of the Dialogflow
CX API. Only the fields set in the file are updated, unless --update-mask
names the fields to update.

```
cxcli agent generative-settings update [agent-name] [flags]
```

## Options

```
  -f, --file string           JSON or YAML file with the generative settings, in the format of the Dialogflow CX API. Use - to read the standard input (required)
  -h, --help[=true|false]     help for update
  -l, --location-id string    Dialogflow CX Location ID of the Project (required)
  -p, --project-id string     Dialogflow CX Project ID (required)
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

* [cxcli agent generative-settings](/cmd/cxcli_agent_generative-settings/)	 - Actions on the generative settings of an agent

