# Export

## Usage

You can find the export functionality within the `cxcli flow export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow_export).

The flow is written to the file you set in the `--output-file` parameter. If you prefer to export it to a Cloud Storage bucket, use the `--uri` parameter instead.

A flow can have transitions to other flows. Set the `--include-referenced-flows` parameter to export those flows too.

## Example

Here is a simple example of the `cxcli flow export` command:

```sh
cxcli flow export "Default Start Flow" --output-file flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow export "Default Start Flow" --output-file flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Flow exported to file: flow.blob
```

And this is how you export the flow, with the flows it references, to Cloud Storage:

```sh
cxcli flow export "Default Start Flow" --include-referenced-flows --uri gs://my-bucket/flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow export "Default Start Flow" --include-referenced-flows --uri gs://my-bucket/flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Flow exported to: gs://my-bucket/flow.blob
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX flows, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/flow).
