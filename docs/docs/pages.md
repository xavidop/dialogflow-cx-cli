# Pages

## What is this?

A Dialogflow CX conversation can be described and visualized as a state machine. The states of a CX session are represented by pages.

Each flow has a number of pages, and all of them together handle a complete conversation on the topics the flow is designed for. At any given moment, exactly one page is the current page: the active state of the conversation. Each page is configured to collect the information from the user that is relevant for the state it represents, with its entry fulfillment, its form and its routes.

With `cxcli`, you can easily interact with the pages of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your pages are located within the `cxcli page` subcommand.

Pages live in a flow, so all the commands need the name of the flow in the `--flow-name` parameter.

## List

You can find the list functionality within the `cxcli page list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_page_list).

```sh
cxcli page list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
Order Status  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
```

## Get

You can find the get functionality within the `cxcli page get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_page_get).

```sh
cxcli page get "Order Status" --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page get "Order Status" --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: Order Status
entryFulfillment:
  messages:
    - text:
        text:
          - Let me check the status of your order.
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
```

## Create

You can find the create functionality within the `cxcli page create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_page_create).

The page is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Page](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.flows.pages) resource. For example:

```yaml title="page.yaml"
displayName: Order Status
entryFulfillment:
  messages:
    - text:
        text:
          - Let me check the status of your order.
form:
  parameters:
    - displayName: order-number
      entityType: projects/-/locations/-/agents/-/entityTypes/sys.number
      required: true
      fillBehavior:
        initialPromptFulfillment:
          messages:
            - text:
                text:
                  - What is your order number?
```

```sh
cxcli page create --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page create --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Page created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
```

## Update

You can find the update functionality within the `cxcli page update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_page_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli page update "Order Status" --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page update "Order Status" --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Page updated
```

## Delete

You can find the delete functionality within the `cxcli page delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_page_delete).

You can delete several pages at once by passing all their names.

If other resources use the page, the command fails. Set the `--force` parameter to delete the page and its references too.

```sh
cxcli page delete "Order Status" --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page delete "Order Status" --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Page deleted: Order Status
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli page` command, please refer to this [page](/cmd/cxcli_page).

If you want to learn more about Dialogflow CX pages, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/page).
