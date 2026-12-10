# Experiments

## What is this?

With an experiment you can compare the performance of several versions of a flow with real traffic. You choose the versions to compare and the percentage of the conversations that each of them gets, and Dialogflow CX collects metrics to tell you which one works better.

With `cxcli`, you can easily interact with the experiments of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your experiments are located within the `cxcli experiment` subcommand.

Experiments live in an environment, so all the commands need the name of the environment in the `--environment` parameter.

## List

You can find the list functionality within the `cxcli experiment list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_list).

```sh
cxcli experiment list --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment list --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
New greeting  projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/experiments/7d9f1b3c-5e2a-4c4d-b6e8-0a2c4e6f8b1d
```

## Get

You can find the get functionality within the `cxcli experiment get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_get).

```sh
cxcli experiment get "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment get "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
definition:
  versionVariants:
    variants:
      - isControlGroup: true
        trafficAllocation: 0.5
        version: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/1
      - trafficAllocation: 0.5
        version: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/2
description: Compares the new greeting with the current one.
displayName: New greeting
experimentLength: 1209600s
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/experiments/7d9f1b3c-5e2a-4c4d-b6e8-0a2c4e6f8b1d
state: DRAFT
```

## Create

You can find the create functionality within the `cxcli experiment create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_create).

The experiment is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Experiment](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.environments.experiments) resource. For example:

```yaml title="experiment.yaml"
displayName: New greeting
description: Compares the new greeting with the current one.
definition:
  versionVariants:
    variants:
      - version: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/1
        trafficAllocation: 0.5
        isControlGroup: true
      - version: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/2
        trafficAllocation: 0.5
experimentLength: 1209600s
```

```sh
cxcli experiment create --file experiment.yaml --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment create --file experiment.yaml --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Experiment created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/experiments/7d9f1b3c-5e2a-4c4d-b6e8-0a2c4e6f8b1d
```

## Update

You can find the update functionality within the `cxcli experiment update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli experiment update "New greeting" --file experiment.yaml --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment update "New greeting" --file experiment.yaml --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Experiment updated
```

## Delete

You can find the delete functionality within the `cxcli experiment delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_delete).

You can delete several experiments at once by passing all their names.

```sh
cxcli experiment delete "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment delete "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Experiment deleted: New greeting
```

## Start

You can find the start functionality within the `cxcli experiment start` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_start).

An experiment is created as a draft. This command starts it, and from that moment the traffic of the environment is split between the versions of the experiment.

```sh
cxcli experiment start "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment start "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Experiment started. State: RUNNING
```

## Stop

You can find the stop functionality within the `cxcli experiment stop` subcommand. You can read the documentation about this command [here](/cmd/cxcli_experiment_stop).

```sh
cxcli experiment stop "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli experiment stop "New greeting" --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Experiment stopped. State: DONE
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli experiment` command, please refer to this [page](/cmd/cxcli_experiment).

If you want to learn more about Dialogflow CX experiments, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.environments.experiments).
