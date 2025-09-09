# Save Article Content

## Problem
Currently our app relies very heavily on the OpenAI Web Search tool, creating two major issues:

1. **Double Web Search Costs**: Both article ingestion and chat conversations use OpenAI's web search to fetch the same article content
2. **Incomplete Content**: OpenAI's web search returns summaries rather than full article text, making chat conversations less effective
3. **Performance Impact**: Every chat message triggers an expensive web search even for articles we've already processed

## Current Flow
- **Ingestion** (service/article.go:171): `ExtractWebContent()` uses OpenAI web search → stores summary-like content
- **Chat** (service/chat.go:205): Prompts OpenAI to "access and read the article at the provided URL using web search"
- **Result**: Same article fetched multiple times, with incomplete content each time

## Solution
Replace OpenAI web search with direct content extraction during ingestion, then use stored content for all chat interactions.

## Implementation

### Phase 1: Content Extraction (Priority)
**Render Article:** Playwright (Go bindings in main container). 
**Extract Content:** Readability (`go-shiori/go-readability` - F1 score 0.943 in benchmarks)
**Storage:** Articles Table (content column already exists)

Replace `openaiClient.ExtractWebContent()` call in `service/article.go:171` with Playwright + Readability extraction.

**Technical Setup:**
- Use `github.com/playwright-community/playwright-go` library
- Browser management handled automatically by Playwright Go bindings
- Keep everything in single Go container (aligns with current architecture)

**Error Handling:**
- If Playwright/Readability extraction fails, store article with empty content
- During chat/summary generation, check if content is empty
- If empty, fallback to OpenAI web search for that specific article
- This preserves article metadata while providing lazy content loading

**Content Quality Validation:**
- Check that extracted content contains at least 5 complete sentences (ending with ., !, or ?)
- If validation fails, treat as extraction failure and store with empty content
- This filters out navigation pages, ads, or incomplete extractions while preserving legitimate short articles

**Migration Strategy:**
- No migration needed (pre-production deployment)
- Existing development articles can remain as-is
- All future articles will use new Playwright+Readability extraction

### Phase 2: Chat Integration
**Modify Chat Prompts:** Update `buildChatPrompt()` in `service/chat.go` to:
- Include `article.Content` directly in prompt
- Remove "access and read the article at the provided URL" instruction
- Use stored content instead of triggering new web searches

## Expected Impact
- **Cost Reduction**: Eliminate duplicate web searches for the same articles
- **Performance**: Faster chat responses (no web search delay)  
- **Quality**: Full article content enables better chat conversations
- **Reliability**: Remove dependency on OpenAI web search reliability

## Implementation Tasks

### Phase 1: Content Extraction Implementation

**1. Setup Dependencies**
- [ ] Add `github.com/playwright-community/playwright-go` to go.mod
- [ ] Add `github.com/go-shiori/go-readability` to go.mod  
- [ ] Update Dockerfile to support Playwright browser installation
- [ ] Test basic Playwright + Readability integration

**2. Create Content Extraction Service**
- [ ] Create new `ContentExtractor` struct in connection package
- [ ] Implement `ExtractArticleContent(url string) (string, error)` method
- [ ] Add Playwright browser initialization and management
- [ ] Integrate go-readability for content parsing
- [ ] Implement sentence counting validation (minimum 5 sentences)

**3. Update Article Service**
- [ ] Replace `openaiClient.ExtractWebContent()` call in `service/article.go:171`
- [ ] Add error handling to store empty content on extraction failure  
- [ ] Update logging to track extraction success/failure rates
- [ ] Test ingestion flow with new content extraction

**4. Testing & Validation**
- [ ] Test extraction on various news sites (HackerNews URLs)
- [ ] Verify content quality compared to current OpenAI extraction
- [ ] Test error handling for problematic URLs
- [ ] Performance testing for extraction speed

### Phase 2: Chat Integration

**5. Update Chat Service**
- [ ] Modify `buildChatPrompt()` in `service/chat.go` to use `article.Content`
- [ ] Remove OpenAI web search instructions from chat prompts
- [ ] Add fallback logic: if content is empty, use OpenAI web search
- [ ] Update prompt to include full article content instead of URL

**6. Testing & Deployment**
- [ ] Test chat conversations with Playwright-extracted content
- [ ] Compare chat quality before/after implementation
- [ ] Test fallback behavior for articles with empty content
- [ ] Monitor OpenAI usage reduction in development

### Phase 3: Monitoring & Optimization

**7. Observability**
- [ ] Add metrics for extraction success rates
- [ ] Track content quality validation results
- [ ] Monitor chat performance improvements
- [ ] Log OpenAI fallback usage patterns

**8. Production Readiness**
- [ ] Docker image optimization for Playwright
- [ ] Error handling and retry logic refinement
- [ ] Documentation update for new content extraction flow
- [ ] Deployment to staging/production environment

