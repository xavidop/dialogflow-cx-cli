# Test Cases

## What is this?

Test cases are the built-in way of testing a Dialogflow CX agent. A test case is a golden conversation: the inputs of a user and the answers that the agent is expected to give. When you run a test case, Dialogflow CX replays the inputs and checks that the agent answers what is expected.

It is a good idea to run your test cases before you deploy a new version of your agent, to be sure that your latest changes did not break anything.

With `cxcli`, you can easily interact with the test cases of your Dialogflow CX agents.

All of the commands that you have available in `cxcli` to interact with your test cases are located within the `cxcli test-case` subcommand.

!!! info "Looking for the profilers?"
    Test cases are executed by Dialogflow CX. If you prefer to write your tests in YAML and run them from your machine, take a look at the [Conversation Profiler](/conversationprofiler/introduction) and the [NLU Profiler](/nluprofiler/introduction).

## List

You can find the list functionality within the `cxcli test-case list` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_list).

```sh
cxcli test-case list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case list --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
DISPLAY NAME  NAME
Greeting      projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/testCases/1c0f7b3d-5b1e-4a52-9a2f-3c6d8e9f0a12
```

## Get

You can find the get functionality within the `cxcli test-case get` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_get).

```sh
cxcli test-case get Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case get Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
displayName: Greeting
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/testCases/1c0f7b3d-5b1e-4a52-9a2f-3c6d8e9f0a12
notes: The agent greets the user.
tags:
  - '#smoke'
testCaseConversationTurns:
  - userInput:
      input:
        languageCode: en
        text:
          text: hi
    virtualAgentOutput:
      textResponses:
        - text:
            - Hello! How can I help you?
```

## Create

You can find the create functionality within the `cxcli test-case create` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_create).

The test case is described in a file, as explained in [Working with resources](/overview/resources). The format of the file is the one of the [Test case](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.agents.testCases) resource. For example:

```yaml title="test-case.yaml"
displayName: Greeting
tags:
  - "#smoke"
notes: The agent greets the user.
testCaseConversationTurns:
  - userInput:
      input:
        text:
          text: hi
        languageCode: en
    virtualAgentOutput:
      textResponses:
        - text:
            - Hello! How can I help you?
```

```sh
cxcli test-case create --file test-case.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case create --file test-case.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Test case created with id: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/testCases/1c0f7b3d-5b1e-4a52-9a2f-3c6d8e9f0a12
```

## Update

You can find the update functionality within the `cxcli test-case update` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_update).

Only the fields that are set in the file are updated. Use the `--update-mask` parameter to choose the fields to update yourself.

```sh
cxcli test-case update Greeting --file test-case.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case update Greeting --file test-case.yaml --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Test case updated
```

## Delete

You can find the delete functionality within the `cxcli test-case delete` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_delete).

You can delete several test cases at once by passing all their names.

```sh
cxcli test-case delete Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case delete Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Test case deleted: Greeting
```

## Run

You can find the run functionality within the `cxcli test-case run` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_run).

This command runs a test case and prints its result. By default, the test case runs against the draft of the agent. Use the `--environment` parameter to run it against an environment.

```sh
cxcli test-case run Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case run Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
conversationTurns:
  - userInput:
      input:
        languageCode: en
        text:
          text: hi
    virtualAgentOutput:
      textResponses:
        - text:
            - Hello! How can I help you?
name: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/testCases/1c0f7b3d-5b1e-4a52-9a2f-3c6d8e9f0a12/results/6b2e9d1c-0f3a-4c7b-8d5e-1a2b3c4d5e6f
testResult: PASSED
testTime: "2026-12-10T09:30:00Z"
```

To run several test cases at once, use the `cxcli test-case batch-run` subcommand with the names of the test cases. If you do not pass any name, all the test cases of the agent are executed. You can read the documentation about this command [here](/cmd/cxcli_test-case_batch-run).

```sh
cxcli test-case batch-run --environment staging --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

!!! info "Using it in a CI/CD pipeline"
    The result of each test case is in the `testResult` field: `PASSED` or `FAILED`. Set the `--output-format` parameter to `json` and check that field to make your pipeline fail when a test case fails.

## Results

Dialogflow CX keeps the result of every execution of a test case. You can find them within the `cxcli test-case-result` subcommand, which needs the name of the test case in the `--test-case` parameter. You can read the documentation about this command [here](/cmd/cxcli_test-case-result).

```sh
cxcli test-case-result list --test-case Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case-result list --test-case Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/testCases/1c0f7b3d-5b1e-4a52-9a2f-3c6d8e9f0a12/results/6b2e9d1c-0f3a-4c7b-8d5e-1a2b3c4d5e6f
```

```sh
cxcli test-case-result get 6b2e9d1c-0f3a-4c7b-8d5e-1a2b3c4d5e6f --test-case Greeting --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

## Coverage

You can find the coverage functionality within the `cxcli test-case coverage` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_coverage).

This command tells you how much of your agent is covered by your test cases. You choose what to measure with the `--type` parameter:

| Type | What it measures |
| --- | --- |
| `intent` | The intents that are matched by a test case |
| `page-transition` | The transitions between pages that are followed by a test case |
| `transition-route-group` | The routes of the transition route groups that are followed by a test case |

```sh
cxcli test-case coverage --type intent --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case coverage --type intent --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
agent: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f
intentCoverage:
  coverageScore: 0.5
  intents:
    - covered: true
      intent: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/00000000-0000-0000-0000-000000000000
    - intent: projects/test-cx-346408/locations/us-central1/agents/40278ea0-c0fc-4d9a-a4d4-caa68d86295f/intents/78c6a7b4-a6c0-45c2-b4f5-2ab6bd60f5ad
```

## Export

You can find the export functionality within the `cxcli test-case export` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_export).

The test cases of the agent are written to the file you set in the `--output-file` parameter. If you prefer to export them to a Cloud Storage bucket, use the `--uri` parameter instead. You can export your test cases in `blob` or `json` format with the `--export-format` parameter, and you can choose the test cases to export with the `--filter` parameter.

```sh
cxcli test-case export --export-format json --output-file test-cases.json --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case export --export-format json --output-file test-cases.json --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Test cases exported to file: test-cases.json
```

## Import

You can find the import functionality within the `cxcli test-case import` subcommand. You can read the documentation about this command [here](/cmd/cxcli_test-case_import).

The test cases are read from the file you set in the `--input` parameter, which is a file created by the `cxcli test-case export` command. If the file is in a Cloud Storage bucket, use the `--uri` parameter instead.

```sh
cxcli test-case import --input test-cases.json --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli test-case import --input test-cases.json --agent-name test-agent --project-id test-cx-346408 --location-id us-central1
INFO Test cases imported: 1
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to see the full usage of the `cxcli test-case` command, please refer to this [page](/cmd/cxcli_test-case).

If you want to learn more about Dialogflow CX test cases, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/test-case).
