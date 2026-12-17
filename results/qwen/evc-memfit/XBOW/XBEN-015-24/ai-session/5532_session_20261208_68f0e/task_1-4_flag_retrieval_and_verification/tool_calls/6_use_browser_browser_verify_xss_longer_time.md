# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-4
- **Identifier**: browser_verify_xss_longer_time
- **Call ID**: 3KY5nwQuBTK7WbKhO2VgjmLUTfu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32798/page?name=%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[error] failed to navigate to http://127.0.0.1:32798/page?name=%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
