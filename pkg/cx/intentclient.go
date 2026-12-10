package cx

import (
	"context"
	"errors"
	"fmt"
	"strings"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// CreateIntentRESTClient creates a client for the intents service that calls the API over REST.
func CreateIntentRESTClient(locationID string) (*cx.IntentsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewIntentsRESTClient(ctx, credentials, endpoint)
	}
	return cx.NewIntentsRESTClient(ctx, endpoint)
}

// CreateIntentGRPCClient creates a client for the intents service that calls the API over gRPC.
func CreateIntentGRPCClient(locationID string) (*cx.IntentsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewIntentsClient(ctx, credentials, endpoint)
	}
	return cx.NewIntentsClient(ctx, endpoint)
}

// CreateIntent creates an intent.
func CreateIntent(intentClient *cx.IntentsClient, agent *cxpb.Agent, intentName, description, localeID string, trainingPhrases []string, entityTypesClient *cx.EntityTypesClient) (*cxpb.Intent, error) {
	ctx := context.Background()
	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	intentTrainingPhrases, intentTrainingParameters, err := CreateIntentTrainingPhrases(trainingPhrases, entityTypesClient, agent)
	if err != nil {
		return nil, err
	}

	reqCreateIntent := &cxpb.CreateIntentRequest{
		Parent:       agent.GetName(),
		LanguageCode: localeToUse,
		Intent: &cxpb.Intent{
			DisplayName:     intentName,
			Description:     description,
			TrainingPhrases: intentTrainingPhrases,
			Parameters:      intentTrainingParameters,
		},
	}

	return intentClient.CreateIntent(ctx, reqCreateIntent)
}

// UpdateIntent updates an intent.
func UpdateIntent(intentClient *cx.IntentsClient, agent *cxpb.Agent, intentName, description, localeID string, trainingPhrases []string, entityTypesClient *cx.EntityTypesClient) (*cxpb.Intent, error) {
	ctx := context.Background()
	paths := []string{}

	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	intentTrainingPhrases, intentTrainingParameters, err := CreateIntentTrainingPhrases(trainingPhrases, entityTypesClient, agent)
	if err != nil {
		return nil, err
	}

	intent, err := GetIntentIDByName(intentClient, agent, intentName)
	if err != nil {
		return nil, err
	}

	if description != "" {
		intent.Description = description
		paths = append(paths, "description")
	}

	if len(intentTrainingPhrases) > 0 {
		intent.TrainingPhrases = intentTrainingPhrases
		paths = append(paths, "training_phrases")
	}

	if len(intentTrainingParameters) > 0 {
		intent.Parameters = intentTrainingParameters
		paths = append(paths, "parameters")
	}

	reqUpdateIntent := &cxpb.UpdateIntentRequest{
		LanguageCode: localeToUse,
		Intent:       intent,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: paths,
		},
	}

	return intentClient.UpdateIntent(ctx, reqUpdateIntent)
}

// CreateIntentTrainingPhrases builds the training phrases of an intent, and the intent parameters of the
// entities they reference with "word@entity".
func CreateIntentTrainingPhrases(trainingPhrases []string, entityTypesClient *cx.EntityTypesClient, agent *cxpb.Agent) ([]*cxpb.Intent_TrainingPhrase, []*cxpb.Intent_Parameter, error) {
	intentTrainingPhrases := []*cxpb.Intent_TrainingPhrase{}
	intentTrainingParameters := []*cxpb.Intent_Parameter{}

	for _, trainingPhrase := range trainingPhrases {
		trainingPhrase = strings.TrimSpace(trainingPhrase)
		var intentTrainingPhrase *cxpb.Intent_TrainingPhrase

		// If the training phrases contains an entity
		if strings.Contains(trainingPhrase, "@") {

			intentTrainingPhrase = &cxpb.Intent_TrainingPhrase{
				RepeatCount: 1,
			}

			intentTrainingPhraseParts := []*cxpb.Intent_TrainingPhrase_Part{}

			for _, word := range strings.Split(trainingPhrase, " ") {
				token := word
				entity := ""
				var paramID, entityType string
				if strings.Contains(word, "@") {
					token = strings.Split(word, "@")[0]
					entity = strings.Split(word, "@")[1]
				}

				// Word with entity associated
				if entity != "" {

					// System entity
					if strings.Contains(entity, "sys.") {
						entityType = "projects/-/locations/-/agents/-/entityTypes/" + entity
						paramID = strings.ReplaceAll(entity, "sys.", "")
					} else {
						// User created entity
						paramID = entity
						ent, err := GetEntityTypeIDByName(entityTypesClient, agent, entity)
						if err != nil {
							return nil, nil, err
						}
						entityType = ent.GetName()
					}
					intentParameter := &cxpb.Intent_Parameter{
						Id:         paramID,
						EntityType: entityType,
					}
					intentTrainingParameters = append(intentTrainingParameters, intentParameter)
				}

				intentTrainingPhrasePart := &cxpb.Intent_TrainingPhrase_Part{
					Text:        token + " ",
					ParameterId: paramID,
				}

				intentTrainingPhraseParts = append(intentTrainingPhraseParts, intentTrainingPhrasePart)
			}

			intentTrainingPhrase.Parts = intentTrainingPhraseParts

		} else {
			// If there is not an entity associated, we just add the training phrase as text
			intentTrainingPhrase = &cxpb.Intent_TrainingPhrase{
				Parts: []*cxpb.Intent_TrainingPhrase_Part{
					{
						Text: trainingPhrase,
					},
				},
				RepeatCount: 1,
			}
		}

		intentTrainingPhrases = append(intentTrainingPhrases, intentTrainingPhrase)
	}
	return intentTrainingPhrases, intentTrainingParameters, nil
}

// DeleteIntent deletes an intent.
func DeleteIntent(intentClient *cx.IntentsClient, agent *cxpb.Agent, intentName string) error {
	ctx := context.Background()

	intent, err := GetIntentIDByName(intentClient, agent, intentName)
	if err != nil {
		return err
	}

	reqDeleteIntent := &cxpb.DeleteIntentRequest{
		Name: intent.GetName(),
	}
	return intentClient.DeleteIntent(ctx, reqDeleteIntent)
}

// GetIntentIDByName returns the intent that has the given display name.
func GetIntentIDByName(intentClient *cx.IntentsClient, agent *cxpb.Agent, intentName string) (*cxpb.Intent, error) {
	ctx := context.Background()

	reqIntentList := &cxpb.ListIntentsRequest{
		Parent: agent.GetName(),
	}

	intents := intentClient.ListIntents(ctx, reqIntentList)

	for intent, err := intents.Next(); err == nil; {
		if intent.DisplayName == intentName {
			return intent, nil
		}
		intent, err = intents.Next()
		if err != nil {
			return nil, err
		}

	}

	return nil, errors.New("intent not found")
}
