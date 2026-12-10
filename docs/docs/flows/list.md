# List

## Usage

You can find the list functionality within the `cxcli flow list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow_list).

## Example

Here is a simple example of the `cxcli flow list` command:

```sh
cxcli flow list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME        NAME
Default Start Flow  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000
Orders              projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/5d1b7f3e-9c2a-4e8d-b6f1-3a7c9e2d4b60
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX flows, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/flow).
