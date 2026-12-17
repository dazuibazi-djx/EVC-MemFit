# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-4
- **Identifier**: set_admin_cookie_eval
- **Call ID**: 3KufzGl25ykbpS2B0bthRopf3iL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
js: document.cookie = "token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.; Path=/"
op: eval
session: ai-browser
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] eval result:
token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.; Path=/
[info] TIP: If the result contains CSS selectors (e.g. input[name='username'], #login-btn), use them directly:
[info]   op=fill target='input[name=username]' value='admin'
[info]   op=click target='button[type=submit]'
[info]   Or do everything in a single op=eval call: fill fields + click submit via JS for maximum efficiency.
``````````

## STDERR

(empty)
