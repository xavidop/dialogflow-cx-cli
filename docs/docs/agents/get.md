# Get

## Usage

You can find the get functionality within the `cxcli agent get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_get).

The agent is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON.

## Example

Here is a simple example of the `cxcli agent get` command:

```sh
cxcli agent get test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli agent get test-agent --project-id test-cx-346408 --location-id us-central1
advancedSettings:
  loggingSettings:
    enableStackdriverLogging: true
defaultLanguageCode: en
displayName: test-agent
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f
timeZone: Europe/Madrid
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX agents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/agent).
