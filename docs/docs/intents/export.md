# Export

## Usage

You can find the export functionality within the `cxcli intent export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_intent_export).

You can export some intents by passing their names to the command. If you do not pass any name, all the intents of the agent are exported.

The intents are written to the file you set in the `--output-file` parameter. If you prefer to export them to a Cloud Storage bucket, use the `--uri` parameter instead.

!!! info "Exported file format"
    You can export your intents in `blob`, `json` or `csv` format with the `--export-format` parameter. The default format is `blob`.

## Example

Here is a simple example of the `cxcli intent export` command:

```sh
cxcli intent export order.status --export-format csv --output-file intents.csv --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli intent export order.status --export-format csv --output-file intents.csv --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Intents exported to file: intents.csv
```

And this is how you export all the intents of the agent to Cloud Storage:

```sh
cxcli intent export --uri gs://my-bucket/intents.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli intent export --uri gs://my-bucket/intents.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Intents exported to: gs://my-bucket/intents.blob
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX intents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/intent).
