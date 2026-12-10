# List

## Usage

You can find the list functionality within the `cxcli agent list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_list).

## Example

Here is a simple example of the `cxcli agent list` command:

```sh
cxcli agent list --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli agent list --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME   NAME
test-agent     projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f
another-agent  projects/test-cx-346408/locations/us-central1/agents/1b6c9a44-0f52-4be3-9a3e-5a0f6e2d7c81
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX agents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/agent).
