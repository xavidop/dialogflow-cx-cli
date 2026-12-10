# Import

## Usage

You can find the import functionality within the `cxcli intent import` subcommand. You can read the documentation about this command [here](/cmd/cxcli_intent_import).

The intents are read from the file you set in the `--input` parameter, which is a file created by the `cxcli intent export` command. If the file is in a Cloud Storage bucket, use the `--uri` parameter instead.

The `--merge-option` parameter tells Dialogflow CX what to do when an imported intent has the display name of an intent that already exists:

| Option | What it does |
| --- | --- |
| `report-conflict` | Does not import anything and reports the conflicts. This is the default |
| `replace` | Replaces the existing intent with the imported one |
| `merge` | Merges the imported intent into the existing one |
| `rename` | Imports the intent with a new display name |
| `keep` | Keeps the existing intent and skips the imported one |

## Example

Here is a simple example of the `cxcli intent import` command:

```sh
cxcli intent import --input intents.blob --merge-option replace --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli intent import --input intents.blob --merge-option replace --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Intents imported: 1
intents:
  - projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX intents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/intent).
