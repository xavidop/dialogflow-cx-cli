# Locations and Operations

## Locations

Dialogflow CX is available in several regions, and every agent lives in one of them. You can find the list of the regions in the [official documentation](https://cloud.google.com/dialogflow/cx/docs/concept/region).

With the `cxcli location` subcommand you can see the locations that are available for your project. You can read the documentation about this command [here](/cmd/cxcli_location).

```sh
cxcli location list --project-id test-cx-346408
```

The above command will give you output similar to the following:

```sh
$ cxcli location list --project-id test-cx-346408
DISPLAY NAME  NAME
global        projects/test-cx-346408/locations/global
us-central1   projects/test-cx-346408/locations/us-central1
europe-west1  projects/test-cx-346408/locations/europe-west1
```

```sh
cxcli location get us-central1 --project-id test-cx-346408
```

## Operations

Some actions of Dialogflow CX take a while, for example exporting an agent, training a flow or running test cases. The API calls them long-running operations.

`cxcli` waits until these operations finish, so usually you do not have to care about them. But if a command is interrupted, or if you want to see the operations that other tools started, you can use the `cxcli operation` subcommand. You can read the documentation about this command [here](/cmd/cxcli_operation).

```sh
cxcli operation list --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli operation list --project-id test-cx-346408 --location-id us-central1
NAME
projects/test-cx-346408/locations/us-central1/operations/1234567890123456789
```

```sh
cxcli operation get 1234567890123456789 --project-id test-cx-346408 --location-id us-central1
```

You can also cancel an operation that is still running:

```sh
cxcli operation cancel 1234567890123456789 --project-id test-cx-346408 --location-id us-central1
```

The above command will give you output similar to the following:

```sh
$ cxcli operation cancel 1234567890123456789 --project-id test-cx-346408 --location-id us-central1
INFO Operation cancelled
```

!!! info "are you running this command in a CI/CD pipeline?"
    If this is the case, we recommend that you set the `--output-format` parameter to `json`.

## Useful Links

If you want to learn more about the long-running operations of Dialogflow CX, refer to the [official documentation](https://cloud.google.com/dialogflow/cx/docs/reference/rest/v3beta1/projects.locations.operations).
