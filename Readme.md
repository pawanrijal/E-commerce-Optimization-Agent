# E-Commerce Optimization Agent 🤖

An intelligent multi-agent system built with Google's Agent Development Kit (ADK) that automates the entire e-commerce product launch workflow from product analysis to pricing strategy and campaign management.

## 🌟 Features

- **Multi-Agent Architecture**: Four specialized AI agents working in sequence
- **Product Analysis**: Automatically analyzes product features and cost structure
- **Smart Copywriting**: Generates compelling product titles and descriptions
- **Competitive Pricing**: Uses Google Search to research competitor prices and suggests optimal pricing
- **Campaign Management**: Reviews and approves the final launch strategy

## 🏗️ Architecture

The system uses a sequential workflow orchestrator that coordinates four specialized agents:

```
┌─────────────────────────────────────────────────────┐
│         E-Commerce Optimization Orchestrator        │
└─────────────────────────────────────────────────────┘
                         │
        ┌────────────────┼────────────────┐
        │                │                │
        ▼                ▼                ▼
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│   Product    │  │  Copywriter  │  │   Pricing    │
│   Analyst    │─▶│    Agent     │─▶│  Strategist  │
└──────────────┘  └──────────────┘  └──────────────┘
                                            │
                                            ▼
                                    ┌──────────────┐
                                    │  Campaign    │
                                    │   Manager    │
                                    └──────────────┘
```

### Agent Responsibilities

1. **Product Analyst Agent**
   - Analyzes initial product input
   - Extracts features and cost of goods
   - Stores product data in shared state

2. **Copywriter Agent**
   - Reads product data from state
   - Generates compelling product titles
   - Creates persuasive product descriptions
   - Outputs listing copy in JSON format

3. **Pricing Strategist Agent**
   - Uses Google Search to find competitor prices
   - Analyzes cost of goods and market prices
   - Recommends optimal selling price (targeting >150% markup)
   - Provides pricing reasoning

4. **Campaign Manager Agent**
   - Reviews listing copy and suggested price
   - Makes final approval decision
   - Generates customer-facing sales message

## 🚀 Getting Started

### Prerequisites

- Go 1.25.3 or higher
- Google API Key with access to Gemini API

### Installation

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd ecommerce-agent
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```
   
   Edit `.env` and add your Google API key:
   ```
   GOOGLE_API_KEY=your_actual_api_key_here
   ```

### Running the Application

1. **Build the application**
   ```bash
   go build -o main
   ```

2. **Run the agent**
   ```bash
   source .env  # Load environment variables
   ./main
   ```

   Or run directly with:
   ```bash
   export GOOGLE_API_KEY=your_api_key_here
   go run main.go
   ```

### Usage Example

When prompted, enter your product description:

```
Enter the product description (e.g., 'stainless steel smart water bottle, cost $20'):
Premium stainless steel smart water bottle, 24oz, cost $20
```

The system will:
1. Analyze the product features
2. Generate compelling copy
3. Research competitor prices
4. Suggest optimal pricing
5. Create a final campaign message

## 📁 Project Structure

```
ecommerce-agent/
├── main.go           # Application entry point and orchestrator setup
├── agents.go         # Specialist agent definitions
├── types.go          # Data structures and type definitions
├── go.mod            # Go module dependencies
├── go.sum            # Dependency checksums
├── .env.example      # Environment variable template
├── .gitignore        # Git ignore rules
└── README.md         # This file
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `GOOGLE_API_KEY` | Your Google API key for Gemini API access | Yes |

### Model Configuration

The application uses `gemini-2.0-flash` by default. You can modify this in `main.go`:

```go
model, err := gemini.NewModel(
    ctx,
    "gemini-2.0-flash",  // Change model here
    &genai.ClientConfig{
        APIKey: apiKey,
    })
```

## 🛠️ Development

### Data Types

**Product**
```go
type Product struct {
    Features    string  `json:"features"`
    CostOfGoods float64 `json:"cost_of_goods"`
}
```

### Adding New Agents

To add a new agent to the workflow:

1. Create the agent function in `agents.go`
2. Add it to the `createSpecialistAgents` function
3. Include it in the orchestrator's `SubAgents` array in `main.go`

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Built with [Google Agent Development Kit (ADK)](https://github.com/google/adk)
- Powered by [Google Gemini AI](https://ai.google.dev/)

## 📧 Contact

For questions or support, please open an issue in the repository.

---

**Note**: Just exploring google ADK for multi agents.
