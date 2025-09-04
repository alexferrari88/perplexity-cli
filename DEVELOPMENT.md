# Development Setup Guide

This guide explains how to set up a development environment with a valid Perplexity API key without committing it to git.

## Getting Your API Key

1. Go to [Perplexity AI Settings](https://www.perplexity.ai/settings/api)
2. Create a new API key
3. Copy the key (starts with `pplx-`)

## Setup Options

### Option 1: Environment Variables (Recommended)

Set the API key in your shell environment:

```bash
# For current session only
export PERPLEXITY_API_KEY="pplx-your-actual-api-key-here"

# Or add to your shell profile (~/.bashrc, ~/.zshrc, ~/.profile)
echo 'export PERPLEXITY_API_KEY="pplx-your-actual-api-key-here"' >> ~/.bashrc
source ~/.bashrc
```

### Option 2: Local .env File

1. Copy the example file:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and add your real API key:
   ```bash
   PERPLEXITY_API_KEY=pplx-your-actual-api-key-here
   ```

3. The CLI will automatically load `.env` files (when implemented).

### Option 3: Local Config File

1. Copy the example config:
   ```bash
   cp config.example.yaml config.yaml
   ```

2. Edit `config.yaml` and add your real API key:
   ```yaml
   api_key: "pplx-your-actual-api-key-here"
   model: "sonar"
   timeout: 30
   ```

3. Use it during development:
   ```bash
   ./perplexity-cli --config config.yaml chat "test query"
   ```

### Option 4: Command Line Flags

Pass the API key directly (less secure, visible in process list):

```bash
./perplexity-cli --api-key "pplx-your-api-key" chat "test query"
```

## Testing During Development

### Unit Tests (No API Key Required)

Most tests use mocked responses:

```bash
go test ./...
```

### Integration Tests (Require API Key)

Set up your API key using any method above, then:

```bash
# Run integration tests
go test -tags=integration ./...

# Or specific integration test
go test -tags=integration ./test/integration/...
```

### Manual Testing

With API key configured:

```bash
# Build and test
go build -o perplexity-cli .
./perplexity-cli chat "What is 2+2?"

# Test with different models
./perplexity-cli chat --model sonar-pro "Complex question"

# Test JSON output
./perplexity-cli chat --output json "test" | jq .
```

## CI/CD Setup

### GitHub Actions Secrets

For automated testing in CI/CD:

1. Go to your GitHub repo settings
2. Navigate to Secrets and variables → Actions  
3. Add a new secret:
   - Name: `PERPLEXITY_API_KEY`
   - Value: Your API key

### GitHub Actions Configuration

Add to your workflow file:

```yaml
- name: Run integration tests
  env:
    PERPLEXITY_API_KEY: ${{ secrets.PERPLEXITY_API_KEY }}
  run: go test -tags=integration ./...
```

## Security Best Practices

### ✅ DO:
- Use environment variables for local development
- Use CI/CD secrets for automated testing
- Use separate API keys for development/testing vs production
- Keep API keys out of logs and error messages
- Rotate API keys periodically

### ❌ DON'T:
- Commit API keys to version control
- Share API keys in chat/email
- Use production API keys for testing
- Hard-code API keys in source code
- Include API keys in screenshots or documentation

## Troubleshooting

### API Key Not Found
```
Error: API key is required (use --api-key flag or PERPLEXITY_API_KEY env var)
```

**Solutions:**
1. Check if environment variable is set: `echo $PERPLEXITY_API_KEY`
2. Verify config file exists and has correct key
3. Try passing via flag: `--api-key "your-key"`

### Invalid API Key
```
Error: API error (401): Invalid API key
```

**Solutions:**
1. Verify the key starts with `pplx-`
2. Check if the key is active in Perplexity settings
3. Try regenerating the API key

### Rate Limiting
```
Error: API error (429): Rate limit exceeded
```

**Solutions:**
1. Wait a moment and retry
2. Use a different API key if available
3. Implement exponential backoff (already in plan)

## Configuration Priority

The CLI follows this configuration priority (highest to lowest):

1. **Command-line flags** (e.g., `--api-key`)
2. **Environment variables** (e.g., `PERPLEXITY_API_KEY`)
3. **Config file** (e.g., `config.yaml`)
4. **Default values**

## Example Development Workflow

1. Set up your API key:
   ```bash
   export PERPLEXITY_API_KEY="pplx-your-key"
   ```

2. Run tests to ensure everything works:
   ```bash
   go test ./...
   ```

3. Build and test manually:
   ```bash
   go build -o perplexity-cli .
   ./perplexity-cli chat "Hello, world!"
   ```

4. Test different features:
   ```bash
   # Different models
   ./perplexity-cli chat --model sonar-pro "research question"
   
   # JSON output
   ./perplexity-cli chat --output json "test" | jq '.choices[0].message.content'
   
   # With citations
   ./perplexity-cli chat --citations "recent news about AI"
   ```

5. Run integration tests:
   ```bash
   go test -tags=integration ./...
   ```

This setup ensures your API key remains secure while allowing full development and testing capabilities.