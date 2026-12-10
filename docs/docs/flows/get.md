# Get

## Usage

You can find the get functionality within the `cxcli flow get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow_get).

The flow is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON. Use the `--locale` parameter to get the texts of another language.

## Example

Here is a simple example of the `cxcli flow get` command:

```sh
cxcli flow get "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow get "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
description: A start flow created along with the agent
displayName: Default Start Flow
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000
nluSettings:
  classificationThreshold: 0.3
  modelType: MODEL_TYPE_STANDARD
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX flows, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/flow).
