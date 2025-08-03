package llm

import (
	"context"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/azure"
	"github.com/openai/openai-go/option"
	"github.com/timsexperiments/csv-to-schema/pkg/env"
)

type azureOpenAIClient struct {
	client openai.Client
}

func NewGitHubOpenAIClient() (Client, error) {
	var endpoint string
	maybeEndpoint := env.MaybeGetString(OpenAITokenEndpointKey)
	if maybeEndpoint == nil {
		endpoint = DefaultOpenAIEndpoint
	} else {
		endpoint = *maybeEndpoint
	}
	var apiVersion string
	maybeApiVersion := env.MaybeGetString(OpenAIAPIVerionKey)
	if maybeApiVersion == nil {
		apiVersion = DefaultAPIVersion
	} else {
		apiVersion = *maybeApiVersion
	}
	apiKey := env.MustGetString(OpenAITokenKey)
	client := openai.NewClient(option.WithAPIKey(apiKey), azure.WithEndpoint(endpoint, apiVersion))
	return &azureOpenAIClient{client: client}, nil
}

func (*azureOpenAIClient) Ask(context.Context, string) string {
	panic("Not implemented")
}
