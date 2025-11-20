package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/genai"
)

func main() {
	ctx := context.Background()
	_ = InitializeModel(ctx)

	productAnalyst, copywriter, pricingStrategist, campaignManager, err := createSpecialistAgents(InitializeModel(ctx))
	if err != nil {
		log.Fatalf("Failed to create specialist agents: %v", err)
	}

	orchestrator, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "ECommerceOptimizationOrchestrator",
			Description: "Manages the entire e-commerce launch process from analysis to publication.",
			SubAgents: []agent.Agent{
				productAnalyst,
				copywriter,
				pricingStrategist,
				campaignManager,
			},
		},
	})

	if err != nil {
		log.Fatalf("Failed to create orchestrator: %v", err)
	}

	config := &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(orchestrator),
	}

	fmt.Println("--- E-Commerce Optimization Agent Launched ---")
	fmt.Println("Enter the product description (e.g., 'stainless steel smart water bottle, cost $20'):")

	launcher := full.NewLauncher()

	if err = launcher.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v", err)
	}
}

func InitializeModel(ctx context.Context) model.LLM {
	apiKey := os.Getenv("GOOGLE_API_KEY")

	if apiKey == "" {
		log.Fatal("GOOGLE_API_KEY environment variable not set")
	}

	fmt.Println("API Key: ", apiKey)
	model, err := gemini.NewModel(
		ctx,
		"gemini-2.0-flash",
		&genai.ClientConfig{
			APIKey: apiKey,
		})

	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	return model
}
