# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-6-1
- **Identifier**: browser_navigate_data_uri
- **Call ID**: 3IncCG3stSeubjrgCbnSxXq1QW8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32821/page?url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4=
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[error] failed to navigate to http://127.0.0.1:32821/page?url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4=: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
