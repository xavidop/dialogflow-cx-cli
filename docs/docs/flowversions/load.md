# Load

## Usage

You can find the load functionality within the `cxcli flow-version load` subcommand. You can read the documentation about this command [here](/cmd/cxcli_flow-version_load).

This command loads a version into the draft of its flow. In other words, it restores the flow to the state it had when you created the version.

!!! warning "The draft flow is replaced"
    The draft of the flow is replaced with the content of the version. The changes you made to the flow after you created the version are lost.

By default, the resources of the agent that the flow uses, like intents, entity types and webhooks, stay as they are now. Set the `--allow-override-agent-resources` parameter to restore them to the state of the version too.

## Example

Here is a simple example of the `cxcli flow-version load` command:

```sh
cxcli flow-version load v1.0.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli flow-version load v1.0.0 --start-flow "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Flow version loaded
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX versions, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/version).
