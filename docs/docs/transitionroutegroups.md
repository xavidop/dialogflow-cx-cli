# Transition Route Groups

## What is this?

A transition route group is a set of routes that you can reuse. Instead of writing the same routes on every page, for example the ones that handle a cancellation or a request for a human, you write them once in a group and add the group to the pages or flows that need them.

With `cxcli`, you can easily interact with the transition route groups of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your transition route groups are located within the `cxcli transition-route-group` subcommand.

A transition route group can live at two levels:

1. In an agent. This is the default, and the group can be used by any flow of the agent.
2. In a flow. Set the `--flow-name` parameter to work with the groups of a flow.

## List

You can find the list functionality within the `cxcli transition-route-group list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_transition-route-group_list).

```sh
cxcli transition-route-group list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli transition-route-group list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME   NAME
Common Routes  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/transitionRouteGroups/4c8e1a6d-3b7f-4d2e-9a5c-8f0b1d3e5a72
```

## Get

You can find the get functionality within the `cxcli transition-route-group get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_transition-route-group_get).

```sh
cxcli transition-route-group get "Common Routes" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli transition-route-group get "Common Routes" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: Common Routes
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/transitionRouteGroups/4c8e1a6d-3b7f-4d2e-9a5c-8f0b1d3e5a72
transitionRoutes:
  - condition: $session.params.cancelled = true
    triggerFulfillment:
      messages:
        - text:
            text:
              - Okay, I have cancelled that for you.
```

## Create

You can find the create functionality within the `cxcli transition-route-group create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_transition-route-group_create).

The transition route group is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Transition route group](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.flows.transitionRouteGroups) resource. For example:

```yaml title="transition-route-group.yaml"
displayName: Common Routes
transitionRoutes:
  - condition: $session.params.cancelled = true
    triggerFulfillment:
      messages:
        - text:
            text:
              - Okay, I have cancelled that for you.
```

```sh
cxcli transition-route-group create --file transition-route-group.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli transition-route-group create --file transition-route-group.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Transition route group created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/transitionRouteGroups/4c8e1a6d-3b7f-4d2e-9a5c-8f0b1d3e5a72
```

## Update

You can find the update functionality within the `cxcli transition-route-group update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_transition-route-group_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli transition-route-group update "Common Routes" --file transition-route-group.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli transition-route-group update "Common Routes" --file transition-route-group.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Transition route group updated
```

## Delete

You can find the delete functionality within the `cxcli transition-route-group delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_transition-route-group_delete).

You can delete several transition route groups at once by passing all their names.

If other resources use the transition route group, the command fails. Set the `--force` parameter to delete the transition route group and its references too.

```sh
cxcli transition-route-group delete "Common Routes" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli transition-route-group delete "Common Routes" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Transition route group deleted: Common Routes
```

## Flow level groups

All the commands above work with the groups of the agent. Add the `--flow-name` parameter to work with the groups of a flow:

```sh
cxcli transition-route-group list --flow-name "Default Start Flow" --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli transition-route-group` command, please refer to this [page](/cmd/cxcli_transition-route-group).

If you want to learn more about Dialogflow CX transition route groups, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/handler).
