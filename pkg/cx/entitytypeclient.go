package cx

import (
	"context"
	"errors"
	"fmt"
	"strings"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"github.com/xavidop/dialogflow-cx-cli/internal/utils"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// CreateEntityTypeRESTClient creates a client for the entity types service that calls the API over REST.
func CreateEntityTypeRESTClient(locationID string) (*cx.EntityTypesClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewEntityTypesRESTClient(ctx, credentials, endpoint)
	}
	return cx.NewEntityTypesRESTClient(ctx, endpoint)
}

// CreateEntityTypeGRPCClient creates a client for the entity types service that calls the API over gRPC.
func CreateEntityTypeGRPCClient(locationID string) (*cx.EntityTypesClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewEntityTypesClient(ctx, credentials, endpoint)
	}
	return cx.NewEntityTypesClient(ctx, endpoint)
}

// CreateEntityType creates an entity type.
func CreateEntityType(entityTypesClient *cx.EntityTypesClient, agent *cxpb.Agent, entityTypeName, localeID string, entities []string, redacted string) (*cxpb.EntityType, error) {
	ctx := context.Background()
	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	entityTypesEntities, err := CreateEntityTypesEntities(entities)
	if err != nil {
		return nil, err
	}

	entityType := &cxpb.EntityType{
		DisplayName: entityTypeName,
		Entities:    entityTypesEntities,
		Kind:        cxpb.EntityType_KIND_MAP,
	}

	if redacted != "" {
		redactedBool, err := utils.ParseBool(redacted)
		if err != nil {
			return nil, err
		}
		entityType.Redact = redactedBool
	}

	reqCreateEntityType := &cxpb.CreateEntityTypeRequest{
		Parent:       agent.GetName(),
		LanguageCode: localeToUse,

		EntityType: entityType,
	}

	return entityTypesClient.CreateEntityType(ctx, reqCreateEntityType)
}

// UpdateEntityType updates an entity type.
func UpdateEntityType(entityTypesClient *cx.EntityTypesClient, agent *cxpb.Agent, entityTypeName, localeID string, entities []string, redacted string) (*cxpb.EntityType, error) {
	ctx := context.Background()
	paths := []string{}

	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	entityTypesEntities, err := CreateEntityTypesEntities(entities)
	if err != nil {
		return nil, err
	}

	entity, err := GetEntityTypeIDByName(entityTypesClient, agent, entityTypeName)
	if err != nil {
		return nil, err
	}

	if len(entityTypesEntities) > 0 {
		entity.Entities = entityTypesEntities
		paths = append(paths, "entities")
	}
	if redacted != "" {
		redactedBool, err := utils.ParseBool(redacted)
		if err != nil {
			return nil, err
		}
		entity.Redact = redactedBool
		paths = append(paths, "redact")
	}

	reqUpdateEntityType := &cxpb.UpdateEntityTypeRequest{
		LanguageCode: localeToUse,
		EntityType:   entity,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: paths,
		},
	}

	return entityTypesClient.UpdateEntityType(ctx, reqUpdateEntityType)
}

// CreateEntityTypesEntities parses entities written as "value@synonym1|synonym2".
func CreateEntityTypesEntities(entities []string) ([]*cxpb.EntityType_Entity, error) {
	entityTypesEntities := []*cxpb.EntityType_Entity{}
	for _, entity := range entities {
		var entityTypesEntity *cxpb.EntityType_Entity
		if strings.Contains(entity, "@") {
			synonyms := strings.Split(strings.Split(entity, "@")[1], "|")
			value := strings.TrimSpace(strings.Split(entity, "@")[0])
			entityTypesEntity = &cxpb.EntityType_Entity{
				Value:    value,
				Synonyms: synonyms,
			}
		} else {
			return nil, errors.New("synonyms not provided")
		}
		entityTypesEntities = append(entityTypesEntities, entityTypesEntity)
	}
	return entityTypesEntities, nil
}

// GetEntityTypeIDByName returns the entity type that has the given display name.
func GetEntityTypeIDByName(entityTypesClient *cx.EntityTypesClient, agent *cxpb.Agent, entityTypeName string) (*cxpb.EntityType, error) {
	ctx := context.Background()

	reqEntityTypeList := &cxpb.ListEntityTypesRequest{
		Parent: agent.GetName(),
	}

	entityTypes := entityTypesClient.ListEntityTypes(ctx, reqEntityTypeList)

	for entityType, err := entityTypes.Next(); err == nil; {
		if entityType.DisplayName == entityTypeName {
			return entityType, nil
		}
		entityType, err = entityTypes.Next()
		if err != nil {
			return nil, err
		}

	}

	return nil, errors.New("entity type not found")
}

// DeleteEntityType deletes an entity type.
func DeleteEntityType(entityTypesClient *cx.EntityTypesClient, agent *cxpb.Agent, entityTypeName, force string) error {
	ctx := context.Background()

	entityType, err := GetEntityTypeIDByName(entityTypesClient, agent, entityTypeName)
	if err != nil {
		return err
	}

	reqDeleteEntityType := &cxpb.DeleteEntityTypeRequest{
		Name: entityType.GetName(),
	}

	if force != "" {
		forceBool, err := utils.ParseBool(force)
		if err != nil {
			return err
		}
		reqDeleteEntityType.Force = forceBool
	}

	return entityTypesClient.DeleteEntityType(ctx, reqDeleteEntityType)
}
