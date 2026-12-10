# Playbooks

## What is this?

Playbooks are the building blocks of the generative agents of Dialogflow CX. Instead of designing a conversation with flows, pages and intents, you describe in natural language what the agent has to achieve, the goal, and how it should do it, the instructions. A large language model follows that description, and it can use tools and other playbooks to do its job.

With `cxcli`, you can easily interact with the playbooks of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your playbooks are located within the `cxcli playbook` subcommand.

## List

You can find the list functionality within the `cxcli playbook list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_list).

```sh
cxcli playbook list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME     NAME
Order Assistant  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f
```

## Get

You can find the get functionality within the `cxcli playbook get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_get).

```sh
cxcli playbook get "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook get "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: Order Assistant
goal: Help customers check the status of their orders.
instruction:
  steps:
    - text: Greet the customer and ask for the order number.
    - text: Look up the order and tell the customer its status.
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f
```

## Create

You can find the create functionality within the `cxcli playbook create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_create).

The playbook is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Playbook](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.playbooks) resource. For example:

```yaml title="playbook.yaml"
displayName: Order Assistant
goal: Help customers check the status of their orders.
instruction:
  steps:
    - text: Greet the customer and ask for the order number.
    - text: Look up the order and tell the customer its status.
```

```sh
cxcli playbook create --file playbook.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook create --file playbook.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f
```

## Update

You can find the update functionality within the `cxcli playbook update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli playbook update "Order Assistant" --file playbook.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook update "Order Assistant" --file playbook.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook updated
```

## Delete

You can find the delete functionality within the `cxcli playbook delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_delete).

You can delete several playbooks at once by passing all their names.

```sh
cxcli playbook delete "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook delete "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook deleted: Order Assistant
```

## Export

You can find the export functionality within the `cxcli playbook export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_export).

The playbook is written to the file you set in the `--output-file` parameter. If you prefer to export it to a Cloud Storage bucket, use the `--uri` parameter instead. You can export your playbook in `blob` or `json` format with the `--export-format` parameter.

```sh
cxcli playbook export "Order Assistant" --output-file playbook.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook export "Order Assistant" --output-file playbook.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook exported to file: playbook.blob
```

## Import

You can find the import functionality within the `cxcli playbook import` subcommand. You can read the documentation about this command [here](/cmd/cxcli_playbook_import).

The playbook is read from the file you set in the `--input` parameter, which is a file created by the `cxcli playbook export` command. If the file is in a Cloud Storage bucket, use the `--uri` parameter instead.

```sh
cxcli playbook import --input playbook.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook import --input playbook.blob --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook imported with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f
```

## Versions

A playbook version is a snapshot of a playbook, with its examples, that you can restore later. All of the commands to work with them are located within the `cxcli playbook-version` subcommand, and they need the name of the playbook in the `--playbook-name` parameter. Playbook versions do not have a display name, so you address them by their ID.

To create a version you only need a file with its description:

```yaml title="playbook-version.yaml"
description: First version of the order assistant
```

```sh
cxcli playbook-version create --file playbook-version.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook-version create --file playbook-version.yaml --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook version created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f/versions/1
```

You can list, get and delete the versions of a playbook:

```sh
cxcli playbook-version list --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook-version list --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f/versions/1
```

And you can restore the playbook to one of its versions:

```sh
cxcli playbook-version restore 1 --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli playbook-version restore 1 --playbook-name "Order Assistant" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Playbook restored: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/playbooks/8b3d5f7a-1c2e-4a6b-9d0f-2e4a6c8b0d1f
```

!!! warning "The playbook is replaced"
    When you restore a version, it becomes the current draft of the playbook.

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli playbook` command, please refer to this [page](/cmd/cxcli_playbook).

If you want to see the full usage of the `cxcli playbook-version` command, please refer to this [page](/cmd/cxcli_playbook-version).

The examples of a playbook have their own [page](/examples).

If you want to learn more about Dialogflow CX playbooks, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/playbook).
