# Import

## Usage

You can find the import functionality within the `cxcli flow import` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow_import).

The flow is read from the file you set in the `--input` parameter, which is a file created by the `cxcli flow export` command. If the file is in a Cloud Storage bucket, use the `--uri` parameter instead.

The exported flow can have settings that the target agent does not support, for example a custom NLU. The `--import-option` parameter tells Dialogflow CX what to do with them:

| Option | What it does |
| --- | --- |
| `keep` | Respects the settings of the exported flow. The import fails if the agent does not support one of them. This is the default |
| `fallback` | Uses the default settings instead of the ones that the agent does not support |

!!! info "Train the flow"
    You should always train a flow before you send queries to it. You can do it with the [train](/flows/train) command.

## Example

Here is a simple example of the `cxcli flow import` command:

```sh
cxcli flow import --input flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow import --input flow.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Flow imported with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX flows, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/flow).
