# Authentication

`cxcli` uses various Google Cloud APIs. By default, the tool uses the default configuration that uses the `gcloud` cli. If you want to use another authentication key you can provide a `json` file with the global `--credentials` parameter.

The `--credentials` file can be a service account key, the user credentials that the `gcloud` cli creates, a workload identity federation configuration or an impersonated service account configuration.

The `cxcli` source code is open source, you can check it out [here](https://github.com/xavidop/dialogflow-cx-cli) to learn more about the actions the tool performs.

Below you can find the roles and the APIs that are required to use this tool.

## Roles needed

### Dialogflow CX

**Dialogflow API Admin**: Provides full access to create, update, query, detect intent, and delete the agent from the console or API. Click [here](https://cloud.google.com/dialogflow/cx/docs/concept/access-control) for more information.

We are using the Admin role because `cxcli` performs the [List agent](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents/list) action.

This role allows you to execute Speech-to-text and Text-to-speech actions

## APIs enabled needed

The following APIs should be enabled on your Google Cloud project if you want to use the respective `cxcli` capabilities:

### Dialogflow CX

You will need to enable the [`Dialogflow API`](https://console.cloud.google.com/apis/library/dialogflow.googleapis.com) on your project. More information [here](https://cloud.google.com/dialogflow/cx/docs)

### Speech-to-text

You will need to enable the `Cloud Speech-to-Text API` on your project. More information [here](https://cloud.google.com/speech-to-text/docs/transcribe-api)

### Text-to-speech

You will need to enable the `Cloud Text-to-Speech API` on your project. More information [here](https://cloud.google.com/text-to-speech/docs/apis)

### Generative AI on Vertex AI

You will need to enable the `Vertex AI API` on your project. More information [here](https://cloud.google.com/vertex-ai/docs/reference)

The `prompt` inputs of the [Conversation Profiler](/conversationprofiler/tests) and the [NLU Profiler](/nluprofiler/tests) generate their text with a Gemini model on Vertex AI, using [Genkit](https://genkit.dev). You can configure it with these environment variables:

| Environment variable | What it sets | Default |
| --- | --- | --- |
| `CXCLI_VERTEXAI_MODEL` | The Gemini model that generates the text | `gemini-3.8-flash` |
| `GOOGLE_CLOUD_LOCATION` | The Vertex AI location that is called | `global` |
