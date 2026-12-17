# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-2-3
- **Identifier**: check_page_loaded_after_timeou
- **Call ID**: 3Klbnp843WLJvcGbUA6F4dVZvcc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
js: 'document.title + '' | '' + document.querySelector(''input[name=name]'') ? document.querySelector(''input[name=name]'').outerHTML : ''no input'''
op: eval
session: ai-browser
timeout: 30
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] no page found in session ai-browser: no pages open in browser "ai-browser"
``````````

## STDERR

(empty)
