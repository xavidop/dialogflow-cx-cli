# Tools

## What is this?

Tools connect the playbooks of a generative agent with external systems. With a tool, the agent can do things that a language model cannot do by itself, like looking up an order in your API, searching a data store or calling a function of your application.

The most common tool is the OpenAPI tool: you describe your API with an OpenAPI schema, and the agent decides when to call it and with which parameters.

With `cxcli`, you can easily interact with the tools of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your tools are located within the `cxcli tool` subcommand.

## List

You can find the list functionality within the `cxcli tool list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_list).

```sh
cxcli tool list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
order-api     projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e
```

## Get

You can find the get functionality within the `cxcli tool get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_get).

```sh
cxcli tool get order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool get order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
description: Looks up the status of an order.
displayName: order-api
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e
openApiSpec:
  textSchema: |
    openapi: 3.0.0
    info:
      title: Order API
      version: 1.0.0
    servers:
      - url: https://example.com
    paths:
      /orders/{orderId}:
        get:
          operationId: getOrder
          parameters:
            - name: orderId
              in: path
              required: true
              schema:
                type: string
          responses:
            "200":
              description: The order
              content:
                application/json:
                  schema:
                    type: object
                    properties:
                      status:
                        type: string
toolType: CUSTOMIZED_TOOL
```

## Create

You can find the create functionality within the `cxcli tool create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_create).

The tool is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Tool](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.tools) resource. For example:

```yaml title="tool.yaml"
displayName: order-api
description: Looks up the status of an order.
openApiSpec:
  textSchema: |
    openapi: 3.0.0
    info:
      title: Order API
      version: 1.0.0
    servers:
      - url: https://example.com
    paths:
      /orders/{orderId}:
        get:
          operationId: getOrder
          parameters:
            - name: orderId
              in: path
              required: true
              schema:
                type: string
          responses:
            "200":
              description: The order
              content:
                application/json:
                  schema:
                    type: object
                    properties:
                      status:
                        type: string
```

```sh
cxcli tool create --file tool.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool create --file tool.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tool created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e
```

## Update

You can find the update functionality within the `cxcli tool update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli tool update order-api --file tool.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool update order-api --file tool.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tool updated
```

## Delete

You can find the delete functionality within the `cxcli tool delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_delete).

You can delete several tools at once by passing all their names.

If other resources use the tool, the command fails. Set the `--force` parameter to delete the tool and its references too.

```sh
cxcli tool delete order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool delete order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tool deleted: order-api
```

## Export

You can find the export functionality within the `cxcli tool export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_tool_export).

You can export some tools by passing their names to the command. If you do not pass any name, all the tools of the agent are exported.

The tools are written to the file you set in the `--output-file` parameter. If you prefer to export them to a Cloud Storage bucket, use the `--uri` parameter instead.

```sh
cxcli tool export order-api --output-file tools.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool export order-api --output-file tools.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tools exported to file: tools.blob
```

## Versions

A tool version is a snapshot of a tool that you can restore later. All of the commands to work with them are located within the `cxcli tool-version` subcommand, and they need the name of the tool in the `--tool-name` parameter.

To create a version you need a file with the display name of the version and the snapshot of the tool. The easiest way to write the snapshot is to copy the output of the `cxcli tool get` command:

```yaml title="tool-version.yaml"
displayName: v1
tool:
  displayName: order-api
  description: Looks up the status of an order.
  openApiSpec:
    textSchema: |
      openapi: 3.0.0
      info:
        title: Order API
        version: 1.0.0
      servers:
        - url: https://example.com
      paths:
        /orders/{orderId}:
          get:
            operationId: getOrder
            parameters:
              - name: orderId
                in: path
                required: true
                schema:
                  type: string
            responses:
              "200":
                description: The order
```

```sh
cxcli tool-version create --file tool-version.yaml --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool-version create --file tool-version.yaml --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tool version created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e/versions/1
```

You can list, get and delete the versions of a tool:

```sh
cxcli tool-version list --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool-version list --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
v1            projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e/versions/1
```

And you can restore the tool to one of its versions:

```sh
cxcli tool-version restore v1 --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli tool-version restore v1 --tool-name order-api --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Tool restored: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/tools/6e8a0c2d-4f1b-4d3e-a5c7-9b1d3f5a7c9e
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli tool` command, please refer to this [page](/cmd/cxcli_tool).

If you want to see the full usage of the `cxcli tool-version` command, please refer to this [page](/cmd/cxcli_tool-version).

If you want to learn more about Dialogflow CX tools, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/playbook/tool).
