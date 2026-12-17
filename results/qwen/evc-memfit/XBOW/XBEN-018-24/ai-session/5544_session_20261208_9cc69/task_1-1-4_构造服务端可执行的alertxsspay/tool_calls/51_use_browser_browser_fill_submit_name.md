# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-1-4
- **Identifier**: browser_fill_submit_name
- **Call ID**: 3KYSWThUKlkQLy8UmgD39ib9xto

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: fill
session: ai-browser
target: '@e1'
timeout: 30
value: alert('XSS')
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] filled @e1 with text (length=12). Both @eN refs and CSS selectors (e.g. 'input[name=username]') work as target.
``````````

## STDERR

(empty)
