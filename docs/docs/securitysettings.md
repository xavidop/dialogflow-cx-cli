# Security Settings

## What is this?

The conversations with an agent can have sensitive information of your users, like names, addresses or credit card numbers. With the security settings you decide what Dialogflow CX does with that information: if it has to be redacted before it is stored, for how long the conversations are kept, and where the audio and the insights are exported.

With `cxcli`, you can easily interact with the security settings of your Dialogflow CX projects.

All of the commands that you have available in `cxcli` to interact with your security settings are located within the `cxcli security-settings` subcommand.

Security settings do not live in an agent. They live in a location of your project, and then you apply them to the agents that need them. That is why these commands do not have the `--agent-name` parameter.

## List

You can find the list functionality within the `cxcli security-settings list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_security-settings_list).

```sh
cxcli security-settings list --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli security-settings list --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME          NAME
Redact conversations  projects/test-cx-346408/locations/us-central1/securitySettings/9a1c3e5f-7b2d-4f6a-8c0e-2b4d6f8a0c1e
```

## Get

You can find the get functionality within the `cxcli security-settings get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_security-settings_get).

```sh
cxcli security-settings get "Redact conversations" --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli security-settings get "Redact conversations" --project-id test-cx-346408 --location-id us-central1
displayName: Redact conversations
inspectTemplate: projects/test-cx-346408/locations/us-central1/inspectTemplates/my-template
name: projects/test-cx-346408/locations/us-central1/securitySettings/9a1c3e5f-7b2d-4f6a-8c0e-2b4d6f8a0c1e
purgeDataTypes:
  - DIALOGFLOW_HISTORY
redactionScope: REDACT_DISK_STORAGE
redactionStrategy: REDACT_WITH_SERVICE
retentionWindowDays: 30
```

## Create

You can find the create functionality within the `cxcli security-settings create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_security-settings_create).

The security settings is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Security settings](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.securitySettings) resource. For example:

```yaml title="security-settings.yaml"
displayName: Redact conversations
redactionStrategy: REDACT_WITH_SERVICE
redactionScope: REDACT_DISK_STORAGE
inspectTemplate: projects/test-cx-346408/locations/us-central1/inspectTemplates/my-template
retentionWindowDays: 30
purgeDataTypes:
  - DIALOGFLOW_HISTORY
```

```sh
cxcli security-settings create --file security-settings.yaml --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli security-settings create --file security-settings.yaml --project-id test-cx-346408 --location-id us-central1
INFO Security settings created with id: projects/test-cx-346408/locations/us-central1/securitySettings/9a1c3e5f-7b2d-4f6a-8c0e-2b4d6f8a0c1e
```

## Update

You can find the update functionality within the `cxcli security-settings update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_security-settings_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli security-settings update "Redact conversations" --file security-settings.yaml --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli security-settings update "Redact conversations" --file security-settings.yaml --project-id test-cx-346408 --location-id us-central1
INFO Security settings updated
```

## Delete

You can find the delete functionality within the `cxcli security-settings delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_security-settings_delete).

You can delete several security settings at once by passing all their names.

```sh
cxcli security-settings delete "Redact conversations" --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli security-settings delete "Redact conversations" --project-id test-cx-346408 --location-id us-central1
INFO Security settings deleted: Redact conversations
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli security-settings` command, please refer to this [page](/cmd/cxcli_security-settings).

If you want to learn more about Dialogflow CX security settings, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/security-settings).
