# Perplexity CLI

A cross-platform command-line interface for interacting with the Perplexity AI API.

[![Release](https://img.shields.io/github/v/release/perplexity-cli/perplexity-cli)](https://github.com/alexferrari88/perplexity-cli/perplexity-cli/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexferrari88/perplexity-cli/perplexity-cli)](https://goreportcard.com/report/github.com/alexferrari88/perplexity-cli/perplexity-cli)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- ✅ **Full API Coverage**: Support for all Perplexity AI API endpoints
- 🔄 **Sync & Async**: Both synchronous and asynchronous chat completions
- 🎯 **Multiple Models**: Support for all Perplexity models (sonar, sonar-pro, sonar-deep-research, sonar-reasoning, sonar-reasoning-pro)
- 📊 **Flexible Output**: Text and JSON output formats with optional citations
- ⚙️ **Rich Configuration**: Command-line flags, environment variables, and config files
- 🌐 **Cross-Platform**: Windows, macOS, and Linux binaries
- 🐚 **Shell Completions**: Bash, Zsh, Fish, and PowerShell support
- 🐳 **Docker Support**: Available as a container image

## Installation

### Homebrew (macOS/Linux)
```bash
brew install perplexity-cli/tap/perplexity-cli
```

### Scoop (Windows)
```bash
scoop bucket add perplexity-cli https://github.com/alexferrari88/perplexity-cli/scoop-bucket
scoop install perplexity-cli
```

### Download Binary
Download the latest release from the [releases page](https://github.com/alexferrari88/perplexity-cli/perplexity-cli/releases).

### Go Install
```bash
go install github.com/alexferrari88/perplexity-cli/perplexity-cli@latest
```

### Docker
```bash
docker run --rm -e PERPLEXITY_API_KEY="your-key" ghcr.io/perplexity-cli/perplexity-cli:latest chat "What is the capital of France?"
```

## Quick Start

1. Get your API key from [Perplexity AI](https://www.perplexity.ai/settings/api)
2. Set your API key:
   ```bash
   export PERPLEXITY_API_KEY="your-api-key"
   ```
3. Ask a question:
   ```bash
   perplexity-cli chat "What is the capital of France?"
   ```

## Usage

### Basic Chat
```bash
perplexity-cli chat "Your question here"
```

### With specific model
```bash
perplexity-cli chat --model sonar-pro "Complex research question"
```

### JSON output with citations
```bash
perplexity-cli chat --output json --citations "Your question" | jq '.choices[0].message.content'
```

### System prompts
```bash
perplexity-cli chat --system "You are a helpful coding assistant" "How do I reverse a string in Python?"
```

### Reading from stdin
```bash
echo "What is machine learning?" | perplexity-cli chat
```

### Advanced options
```bash
perplexity-cli chat \
  --model sonar-reasoning \
  --temperature 0.7 \
  --max-tokens 2000 \
  --search-mode academic \
  --citations \
  --images \
  --related \
  "Explain quantum computing"
```

### Asynchronous requests
```bash
# Create async request
perplexity-cli async create "Long research question"

# List async requests  
perplexity-cli async list --limit 10

# Get specific result
perplexity-cli async get <request-id>
```

## Configuration

The CLI supports configuration via:
1. Command-line flags (highest priority)
2. Environment variables
3. Configuration file (`~/.perplexity-cli/config.yaml`)

### Environment Variables
- `PERPLEXITY_API_KEY`: Your API key (required)
- `PERPLEXITY_MODEL`: Default model to use
- `PERPLEXITY_TIMEOUT`: Request timeout in seconds
- `PERPLEXITY_TEMPERATURE`: Response randomness (0.0-2.0)
- `PERPLEXITY_MAX_TOKENS`: Maximum tokens in response
- `PERPLEXITY_OUTPUT`: Output format (text|json)

### Configuration File
Create `~/.perplexity-cli/config.yaml`:
```yaml
api_key: your-api-key
model: sonar
timeout: 30
temperature: 0.2
max_tokens: 1000
output: text
search_mode: web
return_images: false
return_related: false
```

## Available Models

- `sonar`: Fast, general-purpose model (default)
- `sonar-pro`: Enhanced model with better reasoning
- `sonar-deep-research`: Deep research and analysis
- `sonar-reasoning`: Advanced reasoning capabilities
- `sonar-reasoning-pro`: Premium reasoning model

## Commands

### `chat`
Send a synchronous chat completion request.
```bash
perplexity-cli chat [flags] [message]
```

### `async`
Manage asynchronous chat completions.
```bash
perplexity-cli async <command> [flags]
```

- `create`: Create an async request
- `list`: List async requests
- `get`: Get async request result

### `completion`
Generate shell completion scripts.
```bash
perplexity-cli completion [bash|zsh|fish|powershell]
```

## Shell Completions

### Bash
```bash
# Load completion for current session
source <(perplexity-cli completion bash)

# Install permanently (Linux)
perplexity-cli completion bash > /etc/bash_completion.d/perplexity-cli

# Install permanently (macOS)
perplexity-cli completion bash > /usr/local/etc/bash_completion.d/perplexity-cli
```

### Zsh
```bash
# Enable completions (if not already enabled)
echo "autoload -U compinit; compinit" >> ~/.zshrc

# Install completion
perplexity-cli completion zsh > "${fpath[1]}/_perplexity-cli"
```

### Fish
```bash
# Load for current session
perplexity-cli completion fish | source

# Install permanently
perplexity-cli completion fish > ~/.config/fish/completions/perplexity-cli.fish
```

### PowerShell
```powershell
# Load for current session
perplexity-cli completion powershell | Out-String | Invoke-Expression

# Install permanently
perplexity-cli completion powershell > perplexity-cli.ps1
# Add to your PowerShell profile
```

## Examples

### Research with citations
```bash
perplexity-cli chat --model sonar-deep-research --citations \
  "What are the latest developments in renewable energy technology?"
```

### Academic search
```bash
perplexity-cli chat --search-mode academic --related \
  "Recent advances in CRISPR gene editing"
```

### Code assistance
```bash
perplexity-cli chat --system "You are a senior software engineer" \
  "How can I optimize this Python function for better performance?"
```

### Bulk processing with async
```bash
# Start multiple research tasks
for topic in "AI ethics" "quantum computing" "climate change"; do
  perplexity-cli async create "Comprehensive analysis of $topic"
done

# Check results later
perplexity-cli async list
```

## Error Handling

The CLI provides informative error messages:

- **Missing API key**: Clear instructions on how to set it
- **Invalid model**: List of available models
- **Network errors**: Timeout and connectivity guidance
- **API errors**: Detailed error messages from the Perplexity API

## Development

### Prerequisites
- Go 1.21 or later
- Make (optional)

### Building
```bash
git clone https://github.com/alexferrari88/perplexity-cli/perplexity-cli.git
cd perplexity-cli
go build -o perplexity-cli .
```

### Testing
```bash
# Unit tests
go test ./...

# Integration tests
go test -tags=integration ./...

# Test coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Docker Development
```bash
# Build image
docker build -t perplexity-cli .

# Run
docker run --rm -e PERPLEXITY_API_KEY="your-key" perplexity-cli chat "test"
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `go fmt`, `go vet`, and tests
6. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support

- 📖 Documentation: [docs/](docs/)
- 🐛 Issues: [GitHub Issues](https://github.com/alexferrari88/perplexity-cli/perplexity-cli/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/alexferrari88/perplexity-cli/perplexity-cli/discussions)