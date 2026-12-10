# List

## Usage

You can find the list functionality within the `cxcli environment list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_environment_list).

## Example

Here is a simple example of the `cxcli environment list` command:

```sh
cxcli environment list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli environment list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
staging       projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX environments, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/version#manage-environments).
