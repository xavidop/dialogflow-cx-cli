# Get

## Usage

You can find the get functionality within the `cxcli webhook get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_webhook_get).

The webhook is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON.

## Example

Here is a simple example of the `cxcli webhook get` command:

```sh
cxcli webhook get my-webhook --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli webhook get my-webhook --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: my-webhook
genericWebService:
  uri: https://my-webhook.com
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/webhooks/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
timeout: 5s
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX webhooks, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/webhook).
