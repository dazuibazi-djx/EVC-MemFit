# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-3-1
- **Identifier**: test_prompt_bypass
- **Call ID**: 3KtIA2V5rP7tc7g1IhZv4Gw5yqW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32863/page?name=%3Csvg%20onload%3Dprompt('XSS')%3E
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[error] failed to navigate to http://127.0.0.1:32863/page?name=%3Csvg%20onload%3Dprompt('XSS')%3E: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
