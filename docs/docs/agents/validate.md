# Validate

## Usage

Dialogflow CX can validate an agent and tell you what is wrong with it: pages that cannot be reached, intents without training phrases, missing fulfillments and so on.

You can find the validate functionality within the `cxcli agent validate` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_validate).

This command validates all the flows of the agent and prints the result. If you only want to read the result of the last validation, without running a new one, use the `cxcli agent validation-result` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_validation-result).

The validation messages are written in the language you set in the `--locale` parameter. By default, it is the default language of the agent.

## Example

Here is a simple example of the `cxcli agent validate` command:

```sh
cxcli agent validate test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli agent validate test-agent --project-id test-cx-346408 --location-id us-central1
flowValidationResults:
  - name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/validationResult
    updateTime: "2026-12-10T09:30:00Z"
    validationMessages:
      - detail: Page 'Order Status' is unreachable.
        resourceNames:
          - displayName: Order Status
            name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/flows/00000000-0000-0000-0000-000000000000/pages/7a1c3f0e-2b9d-4e7f-8c55-5d2a1f0b9c33
        resourceType: PAGE
        severity: WARNING
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/validationResult
```

And this is how you read the result of the last validation:

```sh
cxcli agent validation-result test-agent --project-id test-cx-346408 --location-id us-central1
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about the validation of Dialogflow CX agents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/agent#validation).
