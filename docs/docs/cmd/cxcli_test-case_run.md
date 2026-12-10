# cxcli test-case run

run a test case and show its result

```
cxcli test-case run [name] [flags]
```

## Options

```
  -a, --agent-name string    Dialogflow CX Agent Name (required)
      --environment string   Environment name to run the test cases in. Default: the draft environment (optional)
  -h, --help[=true|false]    help for run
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

* [cxcli test-case](/cmd/cxcli_test-case/)	 - Actions on test case commands

