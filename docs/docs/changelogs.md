# Changelogs

## What is this?

Dialogflow CX records every change that is made to an agent: who made it, when, and which resource was created, updated or deleted. This is the change history of the agent, and each of its entries is a changelog.

With `cxcli`, you can easily interact with the changelogs of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your changelogs are located within the `cxcli changelog` subcommand.

Changelogs are created by Dialogflow CX, so you can only read them. The display name of a changelog is the name of the resource that was changed, so you address a changelog by its ID.

## List

You can find the list functionality within the `cxcli changelog list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_changelog_list).

```sh
cxcli changelog list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli changelog list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
Order Status  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/changelogs/5f3b1c2d-9e8a-4b7c-a6d5-0e1f2a3b4c5d
order.status  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/changelogs/1e3a5c7f-9b0d-4f2a-8c4e-6a8c0e2f4b6d
```

## Get

You can find the get functionality within the `cxcli changelog get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_changelog_get).

```sh
cxcli changelog get 5f3b1c2d-9e8a-4b7c-a6d5-0e1f2a3b4c5d --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli changelog get 5f3b1c2d-9e8a-4b7c-a6d5-0e1f2a3b4c5d --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
action: Update
createTime: "2026-12-10T09:30:00Z"
displayName: Order Status
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/changelogs/5f3b1c2d-9e8a-4b7c-a6d5-0e1f2a3b4c5d
resource: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
type: Page
userEmail: user@example.com
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli changelog` command, please refer to this [page](/cmd/cxcli_changelog).

If you want to learn more about Dialogflow CX change history, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/change-history).
