# Sessions

## What is this?

A session is a conversation between a user and a Dialogflow CX agent. You create a session at the beginning of a conversation and use it for each turn of the conversation: Dialogflow CX uses the session to remember the current page and the parameters that were collected.

With `cxcli`, you can send queries to your agent and see everything that it answers. It is very useful for debugging and for scripting.

All of the commands that you have available in `cxcli` to interact with your sessions are located within the `cxcli session` subcommand.

!!! info "Do you want to talk with your agent?"
    These commands send one query and print the whole answer of the API. If you want to have a conversation with your agent from your terminal, the [dialog](/dialog) command is what you are looking for.

## Session ID

If you do not set the `--session-id` parameter, the command starts a new session and prints its ID. Pass that ID in the `--session-id` parameter of the next command to continue the same conversation.

By default, the session uses the draft of the agent. Use the `--environment` parameter to use one of its environments.

## Detect intent

You can find the detect intent functionality within the `cxcli session detect-intent` subcommand. You can read the documentation about this command [here](/cmd/cxcli_session_detect-intent).

This command sends a query to the agent and prints its answer: the intent that was matched, the parameters, the current page and the response messages.

```sh
cxcli session detect-intent --text "where is my order 1234" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session detect-intent --text "where is my order 1234" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Session ID: c0ffee00-1234-4abc-9def-0123456789ab
queryResult:
  currentPage:
    displayName: Order Status
    name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
  languageCode: en
  match:
    confidence: 1
    intent:
      displayName: order.status
      name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
    matchType: INTENT
    parameters:
      order-number: 1234
    resolvedInput: where is my order 1234
  parameters:
    order-number: 1234
  responseMessages:
    - text:
        text:
          - Your order 1234 is on its way.
  text: where is my order 1234
responseId: 0d3c4e5f-8a7b-4c6d-9e1f-2a3b4c5d6e7f-b0f2b4d1
responseType: FINAL
```

The query can be one of these inputs:

| Parameter | Input |
| --- | --- |
| `--text` | A text that the user wrote |
| `--audio` | An audio file with what the user said |
| `--event` | The name of an event to trigger |
| `--dtmf` | The digits that the user pressed on the phone |
| `--intent` | The name of an intent to trigger |

The language of the input is the one you set in the `--locale` parameter. By default, it is the default language of the agent.

For the audio input, you can set the encoding and the sample rate of the file with the `--audio-encoding` and `--sample-rate` parameters. By default, they are `linear-16` and `16000`:

```sh
cxcli session detect-intent --audio hi.wav --session-id c0ffee00-1234-4abc-9def-0123456789ab --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

### Streaming

Set the `--stream` parameter to print the partial responses as they arrive, instead of waiting for the final one. With an audio input, the audio is streamed to the agent and you also get the speech recognition results while they are being processed.

```sh
cxcli session detect-intent --text "where is my order 1234" --stream --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

### Query parameters

A query can have more information than its input: session parameters, the time zone of the user, a payload for your webhook and so on. You can set them with a file in the `--query-params` parameter. The format of the file is the one of the `queryParams` field of the [detect intent](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.sessions/detectIntent) request. For example:

```yaml title="query-params.yaml"
timeZone: America/New_York
parameters:
  customer-tier: gold
```

```sh
cxcli session detect-intent --text "where is my order 1234" --query-params query-params.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

## Match intent

You can find the match intent functionality within the `cxcli session match-intent` subcommand. You can read the documentation about this command [here](/cmd/cxcli_session_match-intent).

This command prints the intents that match a query, with their confidence, but it does not change the session: the agent does not move to another page and no fulfillment is executed. It accepts the same inputs as the detect intent command.

```sh
cxcli session match-intent --text "where is my order 1234" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session match-intent --text "where is my order 1234" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Session ID: c0ffee00-1234-4abc-9def-0123456789ab
matches:
  - confidence: 1
    intent:
      displayName: order.status
      name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
    matchType: INTENT
    parameters:
      order-number: 1234
    resolvedInput: where is my order 1234
text: where is my order 1234
```

## Fulfill intent

You can find the fulfill intent functionality within the `cxcli session fulfill-intent` subcommand. You can read the documentation about this command [here](/cmd/cxcli_session_fulfill-intent).

This command matches a query, as the match intent command does, and then fulfills the best match. The result is the same as with the detect intent command.

```sh
cxcli session fulfill-intent --text "where is my order 1234" --session-id c0ffee00-1234-4abc-9def-0123456789ab --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

## Answer feedback

You can find the answer feedback functionality within the `cxcli session submit-answer-feedback` subcommand. You can read the documentation about this command [here](/cmd/cxcli_session_submit-answer-feedback).

With this command you tell Dialogflow CX if an answer of the agent was good or bad. You need the session ID and the `responseId` of the answer, which you can find in the output of the detect intent command. The rating is `thumbs-up` or `thumbs-down`.

```sh
cxcli session submit-answer-feedback --session-id c0ffee00-1234-4abc-9def-0123456789ab --response-id 0d3c4e5f-8a7b-4c6d-9e1f-2a3b4c5d6e7f-b0f2b4d1 --rating thumbs-down --reason-labels wrong-answer --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session submit-answer-feedback --session-id c0ffee00-1234-4abc-9def-0123456789ab --response-id 0d3c4e5f-8a7b-4c6d-9e1f-2a3b4c5d6e7f-b0f2b4d1 --rating thumbs-down --reason-labels wrong-answer --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Answer feedback submitted
rating: THUMBS_DOWN
ratingReason:
  reasonLabels:
    - wrong-answer
```

## Session entity types

A session entity type extends or replaces the entities of an entity type, but only for one session. For example, you can add the names of the products that a user bought to a `product` entity type while that user is talking with the agent.

All of the commands to work with them are located within the `cxcli session-entity-type` subcommand. They need the ID of the session in the `--session-id` parameter and, if the session is not using the draft of the agent, its environment in the `--environment` parameter.

A session entity type is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [SessionEntityType](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.sessions.entityTypes) resource. Its name has the ID of the entity type that it extends:

```yaml title="session-entity-type.yaml"
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/sessions/my-session/entityTypes/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
entityOverrideMode: ENTITY_OVERRIDE_MODE_SUPPLEMENT
entities:
  - value: express
    synonyms:
      - express
      - next day
```

```sh
cxcli session-entity-type create --file session-entity-type.yaml --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session-entity-type create --file session-entity-type.yaml --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Session entity type created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/sessions/my-session/entityTypes/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
```

A session entity type does not have a display name. You address it by the ID of its entity type:

```sh
cxcli session-entity-type list --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session-entity-type list --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/sessions/my-session/entityTypes/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
```

```sh
cxcli session-entity-type delete 55f56aeb-be30-40a2-8bd6-cbbd6b9cc041 --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli session-entity-type delete 55f56aeb-be30-40a2-8bd6-cbbd6b9cc041 --session-id my-session --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Session entity type deleted: 55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli session` command, please refer to this [page](/cmd/cxcli_session).

If you want to see the full usage of the `cxcli session-entity-type` command, please refer to this [page](/cmd/cxcli_session-entity-type).

If you want to learn more about Dialogflow CX sessions, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/session).

If you want to learn more about Dialogflow CX session entities, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/entity-session).
