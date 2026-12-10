# Get

## Usage

You can find the get functionality within the `cxcli flow-version get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow-version_get).

The flow version is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON.

## Example

Here is a simple example of the `cxcli flow-version get` command:

```sh
cxcli flow-version get v1.0.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow-version get v1.0.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
createTime: "2026-12-10T09:30:00Z"
description: First version
displayName: v1.0.0
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/1
state: SUCCEEDED
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX versions, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/version).
