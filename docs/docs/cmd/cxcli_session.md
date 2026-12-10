# cxcli session

Actions on session commands

```
cxcli session [flags]
```

## Options

```
  -h, --help[=true|false]   help for session
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli](/cmd/cxcli/)	 - Dialogflow CX CLI
* [cxcli session detect-intent](/cmd/cxcli_session_detect-intent/)	 - send a query to an agent and show its answer
* [cxcli session fulfill-intent](/cmd/cxcli_session_fulfill-intent/)	 - match a query and fulfill its best match
* [cxcli session match-intent](/cmd/cxcli_session_match-intent/)	 - show the intents that match a query, without changing the session
* [cxcli session submit-answer-feedback](/cmd/cxcli_session_submit-answer-feedback/)	 - submit the feedback of a user on an answer of the agent

