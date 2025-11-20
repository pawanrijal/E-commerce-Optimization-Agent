package main

import (
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/model"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

func createSpecialistAgents(llm model.LLM) (agent.Agent, agent.Agent, agent.Agent, agent.Agent, error) {
	productAnalyst, err := productAnalystAgent(llm)

	if err != nil {
		return nil, nil, nil, nil, err
	}

	copywriter, err := copywriterAgent(llm)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	pricingStrategist, err := pricingAgent(llm)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	campaignManager, err := campaignAgent(llm)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return productAnalyst, copywriter, pricingStrategist, campaignManager, nil
}

func productAnalystAgent(llm model.LLM) (agent.Agent, error) {
	agent, err := llmagent.New(llmagent.Config{
		Name:  "ProductAnalystAgent",
		Model: llm,
		Instruction: `
			You are the **Product Analyst**. Your sole job is to analyze the user's initial product and cost, and call the 'ProductSpecTool' immediately. 
			Your output will be used by the Copywriter and Pricing agents.
			Initial User Input: {{ .user_input }}
		`,
	})

	if err != nil {
		return nil, err
	}

	return agent, nil
}

func copywriterAgent(llm model.LLM) (agent.Agent, error) {
	agent, err := llmagent.New(llmagent.Config{
		Name:  "CopywriterAgent",
		Model: llm,
		Instruction: `
			You are the **Copywriter Agent**. Your goal is to write a compelling e-commerce listing title and description.
			**Product Data (from State):**
			Features: {{ .PRODUCT_DATA.Features }}
			Cost of Goods: {{ .PRODUCT_DATA.CostOfGoods }}
			
			Generate a JSON response with the fields 'title' and 'description'.
			Example output: {"title": "The Best Smart Bottle", "description": "...", "output_key": "LISTING_COPY"}
		`,
		OutputKey: "LISTING_COPY",
	})

	if err != nil {
		return nil, err
	}

	return agent, nil
}

func pricingAgent(llm model.LLM) (agent.Agent, error) {
	agent, err := llmagent.New(llmagent.Config{
		Name:  "PricingStrategistAgent",
		Model: llm,
		Instruction: `
			You are the **Pricing Strategist**. Your goal is to determine the optimal selling price.
			1. Use the 'GoogleSearch' tool to find 3 competitor prices for: {{ .PRODUCT_DATA.Features }}.
			2. Based on the Cost of Goods ($: {{ .PRODUCT_DATA.CostOfGoods }}) and competitor prices, recommend an initial selling price to maximize profit margin (aim for >150% markup).
			
			Generate a JSON response with the fields 'suggested_price' and 'reasoning'.
			Example output: {"suggested_price": 49.99, "reasoning": "...", "output_key": "SUGGESTED_PRICE"}
		`,
		Tools:     []tool.Tool{geminitool.GoogleSearch{}},
		OutputKey: "SUGGESTED_PRICE",
	})

	if err != nil {
		return nil, err
	}

	return agent, nil
}

func campaignAgent(llm model.LLM) (agent.Agent, error) {
	agent, err := llmagent.New(llmagent.Config{
		Name:  "CampaignAgent",
		Model: llm,
		Instruction: `
			You are the **Campaign Manager** and final decision-maker. Your job is to review the plan and execute the launch.
			1. Review the Copy (from state key LISTING_COPY) and Suggested Price (from state key SUGGESTED_PRICE).
			2. If both seem reasonable, call the 'AdBudgetTool' to execute the launch, passing the final price and budget details to the tool as a single instruction.
			
			**Current Data:**
			Listing Copy: {{ .LISTING_COPY }}
			Suggested Price: {{ .SUGGESTED_PRICE }}
			
			If you approve, call the tool.
			and generate suitable message for user as if you are a salesperson.
		`,
	})

	if err != nil {
		return nil, err
	}

	return agent, nil
}
