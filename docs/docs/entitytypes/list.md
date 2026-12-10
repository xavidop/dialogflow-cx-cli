# List

## Usage

You can find the list functionality within the `cxcli entity-type list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_entity-type_list).

## Example

Here is a simple example of the `cxcli entity-type list` command:

```sh
cxcli entity-type list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli entity-type list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
shipping      projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/entityTypes/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX entity types, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/entity).
