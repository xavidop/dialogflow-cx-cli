# Get

## Usage

You can find the get functionality within the `cxcli generator get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_generator_get).

The generator is printed in YAML or, if you set the `--output-format` parameter to `json`, in JSON.

## Example

Here is a simple example of the `cxcli generator get` command:

```sh
cxcli generator get summarizer --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli generator get summarizer --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: summarizer
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/generators/3f1d7c2a-8f55-4a56-b4d0-0f1c2a9b7e10
promptText:
  text: 'Summarize the conversation in two sentences: $conversation'
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX generators, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/generative/generators).
