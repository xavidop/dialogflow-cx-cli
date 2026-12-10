# Playbook Examples

## What is this?

The examples of a playbook are sample conversations between a user and the agent. They show the large language model how the playbook is expected to behave: what to say, when to use a tool and what to answer with its result. A playbook with good examples gives much better answers, so it is recommended that every playbook has a few of them.

With `cxcli`, you can easily interact with the playbook examples of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your playbook examples are located within the `cxcli example` subcommand.

Examples live in a playbook, so all the commands need the name of the playbook in the `--playbook-name` parameter.

## List

You can find the list functionality within the `cxcli example list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_example_list).

```sh
cxcli example list --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli example list --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
Order status  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f/examples/3a5c7e9b-0d2f-4b6d-8f1a-3c5e7a9b1d3f
```

## Get

You can find the get functionality within the `cxcli example get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_example_get).

```sh
cxcli example get "Order status" --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli example get "Order status" --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
actions:
  - userUtterance:
      text: Where is my order 1234?
  - agentUtterance:
      text: Your order 1234 is on its way and arrives tomorrow.
conversationState: OUTPUT_STATE_OK
description: The customer asks for the status of an order.
displayName: Order status
languageCode: en
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f/examples/3a5c7e9b-0d2f-4b6d-8f1a-3c5e7a9b1d3f
playbookOutput:
  executionSummary: The customer got the status of the order.
```

## Create

You can find the create functionality within the `cxcli example create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_example_create).

The example is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Example](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.playbooks.examples) resource. For example:

```yaml title="example.yaml"
displayName: Order status
description: The customer asks for the status of an order.
languageCode: en
conversationState: OUTPUT_STATE_OK
actions:
  - userUtterance:
      text: Where is my order 1234?
  - agentUtterance:
      text: Your order 1234 is on its way and arrives tomorrow.
playbookOutput:
  executionSummary: The customer got the status of the order.
```

```sh
cxcli example create --file example.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli example create --file example.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Example created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f/examples/3a5c7e9b-0d2f-4b6d-8f1a-3c5e7a9b1d3f
```

## Update

You can find the update functionality within the `cxcli example update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_example_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli example update "Order status" --file example.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli example update "Order status" --file example.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Example updated
```

## Delete

You can find the delete functionality within the `cxcli example delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_example_delete).

You can delete several examples at once by passing all their names.

```sh
cxcli example delete "Order status" --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli example delete "Order status" --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Example deleted: Order status
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli example` command, please refer to this [page](/cmd/cxcli_example).

If you want to learn more about Dialogflow CX playbook examples, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/playbook/example).
