# Quick Start - Testing with Real API Key

Get up and running with the Perplexity CLI in under 2 minutes.

## Step 1: Get Your API Key

1. **Sign up/Login** to [Perplexity AI](https://www.perplexity.ai/)
2. **Go to API Settings**: [https://www.perplexity.ai/settings/api](https://www.perplexity.ai/settings/api)  
3. **Create API Key**: Click "Generate" button
4. **Copy the key** (starts with `pplx-`)

## Step 2: Set Up for Development

Choose **one** of these methods:

### Method A: Environment Variable (Easiest)
```bash
export PERPLEXITY_API_KEY="pplx-your-actual-key-here"
```

### Method B: Local Config File
```bash
# Copy example and edit
cp config.example.yaml config.yaml

# Edit config.yaml - replace with your real key:
api_key: "pplx-your-actual-key-here"
```

### Method C: .env File  
```bash
# Copy example and edit
cp .env.example .env

# Edit .env - replace with your real key:
PERPLEXITY_API_KEY=pplx-your-actual-key-here
```

## Step 3: Test Your Setup

### Build and Test
```bash
# Build the CLI
go build -o perplexity-cli .

# Test with a simple query
./perplexity-cli chat "What is 2 + 2?"
```

**Expected output:**
```
2 + 2 equals 4.
```

### Try Different Features
```bash
# Use a more powerful model
./perplexity-cli chat --model sonar-pro "Explain quantum computing"

# Get JSON output
./perplexity-cli chat --output json "Hello" | jq '.choices[0].message.content'

# Include citations
./perplexity-cli chat --citations "Latest news about AI"

# Academic search mode
./perplexity-cli chat --search-mode academic "Recent research on climate change"
```

## Step 4: Verify Everything Works

Run the test suite:
```bash
# Unit tests (no API key needed)
go test ./...

# Integration tests (requires API key)  
go test -tags=integration ./...
```

## Troubleshooting

### Problem: "API key is required"
**Solution:** Make sure you've set the API key using one of the methods above.

Check if it's set:
```bash
echo $PERPLEXITY_API_KEY
```

### Problem: "Invalid API key" (401 error)
**Solutions:**
- Verify the key starts with `pplx-`
- Check if you copied the full key
- Try regenerating the key in Perplexity settings

### Problem: "Rate limit exceeded" (429 error) 
**Solution:** Wait a moment and try again. Free tier has rate limits.

### Problem: No response or timeout
**Solutions:**
- Check your internet connection
- Try increasing timeout: `--timeout 60`
- Check Perplexity API status

## Next Steps

Once everything is working:

1. **Read the full implementation plan**: `plans/perplexity_cli_implementation.md`
2. **Check development guide**: `DEVELOPMENT.md` 
3. **Start implementing**: Begin with Phase 1 of the plan
4. **Run tests frequently**: Ensure your changes don't break existing functionality

## API Usage Tips

- **Free tier limits**: ~20 requests per day
- **Pro tier**: Higher limits, access to better models
- **Rate limiting**: Space out requests if testing heavily
- **Model selection**: 
  - `sonar`: Fast, lightweight
  - `sonar-pro`: More comprehensive
  - `sonar-deep-research`: Most thorough (uses reasoning tokens)

## Security Reminder

⚠️ **Never commit your API key to git!**

The `.gitignore` is already configured to exclude:
- `config.yaml`
- `.env` 
- Any files with API keys

Your API key should only exist in:
- Environment variables
- Local config files (gitignored)
- CI/CD secrets (for automation)