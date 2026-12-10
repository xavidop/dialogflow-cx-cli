# Deploy

## Usage

You can find the deploy functionality within the `cxcli environment deploy-flow` subcommand. You can read the documentation about this command [here](/cmd/cxcli_environment_deploy-flow).

This command deploys a version of a flow to an environment. It is the continuous deployment of Dialogflow CX: the test cases that are configured in the environment can be executed as part of the deployment. You can find more information about these test cases on the [CI/CD](/environments/cicd) page.

You select the version with two parameters: `--start-flow` is the name of the flow, and `--flow-version` is the name of its version.

## Deployments

Every execution of this command creates a deployment. With the `cxcli deployment` subcommand you can list the deployments of an environment and see their result. You can read the documentation about this command [here](/cmd/cxcli_deployment).

## Example

Here is a simple example of the `cxcli environment deploy-flow` command:

```sh
cxcli environment deploy-flow staging --start-flow "Default Start Flow" --flow-version v1.1.0 --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli environment deploy-flow staging --start-flow "Default Start Flow" --flow-version v1.1.0 --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Flow version deployed with deployment id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/deployments/2d4f6a8c-1b3e-4d5f-9a7c-6e8f0a1b2c3d
```

And this is how you see the deployments of the environment:

```sh
cxcli deployment list --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli deployment list --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/deployments/2d4f6a8c-1b3e-4d5f-9a7c-6e8f0a1b2c3d
```

```sh
cxcli deployment get 2d4f6a8c-1b3e-4d5f-9a7c-6e8f0a1b2c3d --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli deployment get 2d4f6a8c-1b3e-4d5f-9a7c-6e8f0a1b2c3d --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
endTime: "2026-12-10T09:30:00Z"
flowVersion: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/versions/1
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/environments/9e2c1d3f-6a61-4bb0-9d63-0a1f1c8e5a11/deployments/2d4f6a8c-1b3e-4d5f-9a7c-6e8f0a1b2c3d
startTime: "2026-12-10T09:30:00Z"
state: SUCCEEDED
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about the continuous deployment of Dialogflow CX, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/continuous-tests).
