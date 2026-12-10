# Get

## Usage

You can find the get functionality within the `cxcli intent get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_intent_get).

The intent is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON. Use the `--locale` parameter to get the training phrases of another language.

## Example

Here is a simple example of the `cxcli intent get` command:

```sh
cxcli intent get order.status --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli intent get order.status --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: order.status
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
priority: 500000
trainingPhrases:
  - id: 5c1f1b9e
    parts:
      - text: where is my order
    repeatCount: 1
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX intents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/intent).
