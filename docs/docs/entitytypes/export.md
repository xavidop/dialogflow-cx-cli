# Export

## Usage

You can find the export functionality within the `cxcli entity-type export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_entity-type_export).

You can export some entity types by passing their names to the command. If you do not pass any name, all the entity types of the agent are exported.

The entity types are written to the file you set in the `--output-file` parameter. If you prefer to export them to a Cloud Storage bucket, use the `--uri` parameter instead.

!!! info "Exported file format"
    You can export your entity types in `blob` or `json` format with the `--export-format` parameter. The default format is `blob`. When you choose `json` format, the output file is going to be a `zip` file.

## Example

Here is a simple example of the `cxcli entity-type export` command:

```sh
cxcli entity-type export shipping --export-format json --output-file entity-types.zip --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli entity-type export shipping --export-format json --output-file entity-types.zip --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Entity types exported to file: entity-types.zip
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about Dialogflow CX entity types, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/entity).
