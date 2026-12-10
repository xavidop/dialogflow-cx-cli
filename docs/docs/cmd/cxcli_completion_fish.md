# cxcli completion fish

Generate the autocompletion script for fish

## Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	cxcli completion fish | source

To load completions for every new session, execute once:

	cxcli completion fish > ~/.config/fish/completions/cxcli.fish

You will need to start a new shell for this setup to take effect.


```
cxcli completion fish [flags]
```

## Options

```
  -h, --help[=true|false]              help for fish
      --no-descriptions[=true|false]   disable completion descriptions
```

## Options inherited from parent commands

```
  -c, --credentials string               Google Cloud credentials JSON file path (optional)
  -o, --output-format string             Output Format. Options: text, json. Default: text (optional) (default "text")
  -u, --skip-update-check[=true|false]   Skip the check for updates check run before every command (optional)
  -v, --verbose[=true|false]             verbose error output (with stack trace) (optional)
```

## See also

* [cxcli completion](/cmd/cxcli_completion/)	 - Generate the autocompletion script for the specified shell

