# Import

## Usage

You can find the import functionality within the `cxcli entity-type import` subcommand. You can read the documentation about this command [here](/cmd/cxcli_entity-type_import).

The entity types are read from the file you set in the `--input` parameter, which is a file created by the `cxcli entity-type export` command. If the file is in a Cloud Storage bucket, use the `--uri` parameter instead.

The `--merge-option` parameter tells Dialogflow CX what to do when an imported entity type has the display name of an entity type that already exists:

| Option | What it does |
| --- | --- |
| `report-conflict` | Does not import anything and reports the conflicts. This is the default |
| `replace` | Replaces the existing entity type with the imported one |
| `merge` | Merges the imported entity type into the existing one |
| `rename` | Imports the entity type with a new display name |
| `keep` | Keeps the existing entity type and skips the imported one |

If the file has only one entity type, you can import its entities into an existing entity type with the `--target-entity-type` parameter.

## Example

Here is a simple example of the `cxcli entity-type import` command:

```sh
cxcli entity-type import --input entity-types.blob --merge-option merge --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli entity-type import --input entity-types.blob --merge-option merge --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Entity types imported: 1
entityTypes:
  - projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/entityTypes/55f56aeb-be30-40a2-8bd6-cbbd6b9cc041
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX entity types, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/entity).
