# Generative settings

## Usage

The generative settings of an agent configure its generative features: the banned phrases, the fallback prompts, the knowledge connector and the model.

You can find this functionality within the `cxcli agent generative-settings` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_generative-settings).

## Get

You can find the get functionality within the `cxcli agent generative-settings get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_generative-settings_get).

```sh
cxcli agent generative-settings get test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli agent generative-settings get test-agent --project-id test-cx-346408 --location-id us-central1
generativeSafetySettings:
  bannedPhrases:
    - languageCode: en
      text: competitor
languageCode: en
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/generativeSettings
```

## Update

You can find the update functionality within the `cxcli agent generative-settings update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_agent_generative-settings_update).

The generative settings are described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [GenerativeSettings](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/GenerativeSettings) resource. For example:

```yaml title="generative-settings.yaml"
languageCode: en
generativeSafetySettings:
  bannedPhrases:
    - text: competitor
      languageCode: en
```

```sh
cxcli agent generative-settings update test-agent --file generative-settings.yaml --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli agent generative-settings update test-agent --file generative-settings.yaml --project-id test-cx-346408 --location-id us-central1
INFO Generative settings updated
```

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about the generative settings of Dialogflow CX agents, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/generative/generative-settings).
