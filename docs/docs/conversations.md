# Conversation History

## What is this?

When the interaction logging is enabled in an agent, Dialogflow CX stores the conversations that the agent has with its users. Each conversation has all its interactions: what the user said, what the agent answered, and the intents, flows and pages that were involved. It is very useful to understand how your agent behaves with real users.

With `cxcli`, you can easily interact with the conversation history of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your conversation history are located within the `cxcli conversation` subcommand.

Conversations do not have a display name, so you address them by their ID.

## List

You can find the list functionality within the `cxcli conversation list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_conversation_list).

```sh
cxcli conversation list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli conversation list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/conversations/0b2d4f6a-8c1e-4a3c-9e5f-7b9d1f3a5c7e
```

## Get

You can find the get functionality within the `cxcli conversation get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_conversation_get).

This command prints the whole conversation, with all its interactions.

```sh
cxcli conversation get 0b2d4f6a-8c1e-4a3c-9e5f-7b9d1f3a5c7e --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

## Delete

You can find the delete functionality within the `cxcli conversation delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_conversation_delete).

You can delete several conversations at once by passing all their IDs.

```sh
cxcli conversation delete 0b2d4f6a-8c1e-4a3c-9e5f-7b9d1f3a5c7e --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli conversation delete 0b2d4f6a-8c1e-4a3c-9e5f-7b9d1f3a5c7e --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Conversation deleted: 0b2d4f6a-8c1e-4a3c-9e5f-7b9d1f3a5c7e
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli conversation` command, please refer to this [page](/cmd/cxcli_conversation).

If you want to learn more about Dialogflow CX conversation history, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.conversations).
