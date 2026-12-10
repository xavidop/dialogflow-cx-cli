# Compare

## Usage

You can find the compare functionality within the `cxcli flow-version compare` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow-version_compare).

This command compares two versions of a flow: the base version and the target version. It prints the content of both versions in JSON, so that you can see what changed between them.

Use `draft` as the name of a version to compare with the draft of the flow.

## Example

Here is a simple example of the `cxcli flow-version compare` command:

```sh
cxcli flow-version compare v1.0.0 v1.1.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow-version compare v1.0.0 v1.1.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
baseVersionContentJson: '{"displayName": "Default Start Flow", "description": "v1"}'
compareTime: "2026-12-10T09:30:00Z"
targetVersionContentJson: '{"displayName": "Default Start Flow", "description": "v2"}'
```

And this is how you compare a version with the draft of the flow:

```sh
cxcli flow-version compare v1.1.0 draft --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX versions, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/version).
