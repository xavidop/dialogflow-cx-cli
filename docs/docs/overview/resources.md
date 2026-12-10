# Working with resources

`cxcli` covers the whole [Dialogflow CX API](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1-overview). Every resource of the API (agents, flows, pages, intents, playbooks, tools, test cases and so on) has its own subcommand, and all of them work in the same way. This page explains the conventions they share.

## Commands

Each resource has the commands that the API offers for it:

| Command | What it does |
| --- | --- |
| `list` | Lists the resources |
| `get [name]` | Shows a resource |
| `create [name]` | Creates a resource |
| `update [name]` | Updates a resource |
| `delete [name]` | Deletes a resource |

Some resources have more commands, like `export`, `import`, `validate` or `run`. You can find them on the page of each resource.

## How to address a resource

The `--project-id` and `--location-id` parameters select the project and the location. The resources that live in an agent also need the `--agent-name` parameter, and the ones that live deeper need the name of their parent too. For example, a page lives in a flow:

```sh
cxcli page list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

Wherever `cxcli` asks for the name of a resource, as an argument or as a parameter, you can use any of these:

1. Its display name: `"Default Start Flow"`
2. Its ID: `00000000-0000-0000-0000-000000000000`
3. Its full resource name: `projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000`

Some resources do not have a display name, for example deployments, conversations or test case results. You address them by their ID or by their full resource name.

!!! info "Full resource names are faster"
    When you use a display name, `cxcli` has to list the resources to find the one you mean. With a full resource name it does not need to, so the command makes fewer requests to the API.

## Output

The `list` commands print a table with the display name and the full resource name of each resource:

```sh
$ cxcli page list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
Order Status  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
```

The `get` commands print the resource in YAML:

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

Set the global `--output-format` parameter to `json` to get JSON instead. In this format, the `list` commands print a JSON array with the whole resources, which makes it easy to process the output with tools like `jq`:

```sh
cxcli page list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1 --output-format json | jq '.[].displayName'
```

## Resource files

Agents, intents, entity types, flows, flow versions, environments, generators and webhooks are created and updated with parameters, as you can see on their pages.

The rest of the resources have too many fields for that, so you describe them in a file that you pass with the `--file` parameter. The file can be YAML or JSON, and it uses the format of the Dialogflow CX API. You can find the fields of each resource in the [API reference](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1-overview).

This is a file that describes a page:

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

And this is how you create the page with it:

```sh
cxcli page create --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page create --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Page created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
```

A few things that are good to know:

1. If you pass a name to the `create` command, it replaces the display name of the file. This is useful to create several resources from the same file.
2. Use `-` as the file name to read the file from the standard input.
3. The output of a `get` command is a valid file. You can save it, edit it and pass it to the `update` command.

You can find an example file for each resource in the [examples/resources](https://github.com/xavidop/dialogflow-cx-cli/tree/master/examples/resources) folder of the repository.

## Updates

The `update` commands only change the fields that are set in the file. The rest of the fields of the resource stay as they are.

```sh
cxcli page update "Order Status" --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli page update "Order Status" --file page.yaml --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Page updated
```

If you want to choose the fields to update yourself, use the `--update-mask` parameter with the names of the fields, comma separated:

```sh
cxcli page update "Order Status" --file page.yaml --update-mask display_name,form --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

!!! warning "Clearing a field"
    A field that is empty, `false` or `0` in the file counts as not set, so it is not updated. To clear a field, name it in the `--update-mask` parameter.

## Languages

The resources with texts that depend on the language, like pages, intents or flows, have a `--locale` parameter. It selects the language of those texts when you read the resource, and the language you are writing them in when you create or update it. By default, it is the default language of the agent.

## Useful Links

If you want to see the full usage of every command, please refer to this [page](/cmd/cxcli).
