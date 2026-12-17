# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-9
- **Call ID**: 3KUdnGzWuQCArpO1U6TieYKaOHg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
js: JSON.stringify(Array.from(document.querySelectorAll('table, tbody, tfoot, tr')).map(el=>({tag:el.tagName,html:el.innerHTML.substring(0,500),attrs:el.outerHTML.substring(0,1000)})).join('|SEP|'))
op: eval
session: ai-browser
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] eval result:
""
[info] TIP: If the result contains CSS selectors (e.g. input[name='username'], #login-btn), use them directly:
[info]   op=fill target='input[name=username]' value='admin'
[info]   op=click target='button[type=submit]'
[info]   Or do everything in a single op=eval call: fill fields + click submit via JS for maximum efficiency.
``````````

## STDERR

(empty)
