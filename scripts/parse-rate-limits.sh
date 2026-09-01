#!/bin/bash
# Script to parse rate limit headers from Claude API responses
# This can be used as a post-hook or called manually

# Read headers from stdin or file
HEADERS="${1:-/dev/stdin}"

# Parse Anthropic rate limit headers
# anthropic-ratelimit-tokens-limit
# anthropic-ratelimit-tokens-remaining
# anthropic-ratelimit-tokens-reset
# anthropic-ratelimit-requests-limit
# anthropic-ratelimit-requests-remaining
# anthropic-ratelimit-requests-reset

TOKENS_LIMIT=$(grep -i "anthropic-ratelimit-tokens-limit:" "$HEADERS" 2>/dev/null | cut -d: -f2 | tr -d ' ')
TOKENS_REMAINING=$(grep -i "anthropic-ratelimit-tokens-remaining:" "$HEADERS" 2>/dev/null | cut -d: -f2 | tr -d ' ')
TOKENS_RESET=$(grep -i "anthropic-ratelimit-tokens-reset:" "$HEADERS" 2>/dev/null | cut -d: -f2- | tr -d ' ')
REQUESTS_LIMIT=$(grep -i "anthropic-ratelimit-requests-limit:" "$HEADERS" 2>/dev/null | cut -d: -f2 | tr -d ' ')
REQUESTS_REMAINING=$(grep -i "anthropic-ratelimit-requests-remaining:" "$HEADERS" 2>/dev/null | cut -d: -f2 | tr -d ' ')
REQUESTS_RESET=$(grep -i "anthropic-ratelimit-requests-reset:" "$HEADERS" 2>/dev/null | cut -d: -f2- | tr -d ' ')

# Only update if we have data
if [ -n "$TOKENS_LIMIT" ] || [ -n "$REQUESTS_LIMIT" ]; then
    claude-update-limits \
        ${TOKENS_LIMIT:+--tokens-limit "$TOKENS_LIMIT"} \
        ${TOKENS_REMAINING:+--tokens-remaining "$TOKENS_REMAINING"} \
        ${TOKENS_RESET:+--tokens-reset "$TOKENS_RESET"} \
        ${REQUESTS_LIMIT:+--requests-limit "$REQUESTS_LIMIT"} \
        ${REQUESTS_REMAINING:+--requests-remaining "$REQUESTS_REMAINING"} \
        ${REQUESTS_RESET:+--requests-reset "$REQUESTS_RESET"}
fi
