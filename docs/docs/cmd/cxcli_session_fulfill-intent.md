# cxcli session fulfill-intent

match a query and fulfill its best match

## Synopsis

Match a query and fulfill its best match.

The query is matched as in the match-intent command. Then its best match is
fulfilled, which updates the session.

```
cxcli session fulfill-intent [flags]
```

## Options

```
  -a, --agent-name string       Dialogflow CX Agent Name (required)
      --audio string            Audio input: the audio file with the user utterance
      --audio-encoding string   Encoding of the audio file. Possible values: linear-16, flac, mulaw, amr, amr-wb, ogg-opus, speex-with-header-byte or alaw. Default: linear-16 (optional) (default "linear-16")
      --dtmf string             DTMF input: the digits the user pressed
      --environment string      Environment name (optional)
      --event string            Event input: the name of the event to trigger
  -h, --help[=true|false]       help for fulfill-intent
      --intent string           Intent input: the name of the intent to trigger
  -e, --locale string           Locale of the input. Default: agent locale (optional)
  -l, --location-id string      Dialogflow CX Location ID of the Project (required)
  -p, --project-id string       Dialogflow CX Project ID (required)
      --query-params string     JSON or YAML file with the query parameters, in the format of the Dialogflow CX API (optional)
      --sample-rate int32       Sample rate in hertz of the audio file. Default: 16000 (optional) (default 16000)
      --session-id string       Session ID. Default: a new session (optional)
  -t, --text string             Text input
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

