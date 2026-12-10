# List

## Usage

You can find the list functionality within the `cxcli intent list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_intent_list).

## Example

Here is a simple example of the `cxcli intent list` command:

```sh
cxcli intent list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli intent list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME             NAME
Default Welcome Intent   projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/00000000-0000-0000-0000-000000000000
Default Negative Intent  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/00000000-0000-0000-0000-000000000001
order.status             projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX intents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/intent).
