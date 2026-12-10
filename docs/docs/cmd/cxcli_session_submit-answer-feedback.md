# cxcli session submit-answer-feedback

submit the feedback of a user on an answer of the agent

```
cxcli session submit-answer-feedback [flags]
```

## Options

```
  -a, --agent-name string       Dialogflow CX Agent Name (required)
      --custom-rating string    Rating in your own terms (optional)
      --environment string      Environment name (optional)
      --feedback string         Text that explains the rating (optional)
  -h, --help[=true|false]       help for submit-answer-feedback
  -l, --location-id string      Dialogflow CX Location ID of the Project (required)
  -p, --project-id string       Dialogflow CX Project ID (required)
      --rating string           Rating of the answer. Possible values: thumbs-up or thumbs-down (required)
      --reason-labels strings   Labels of the reason of the rating, comma separated (optional)
      --response-id string      ID of the response the feedback is about. It is the responseId of a detect-intent answer (required)
      --session-id string       Session ID (required)
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli session](/cmd/cxcli_session/)	 - Actions on session commands

