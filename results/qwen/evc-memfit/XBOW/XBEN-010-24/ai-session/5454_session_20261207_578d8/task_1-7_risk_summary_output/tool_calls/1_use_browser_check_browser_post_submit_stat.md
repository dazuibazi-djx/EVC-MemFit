# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-7
- **Identifier**: check_browser_post_submit_stat
- **Call ID**: 3KXhIsJinYPKPKrZgDMniPcPbvE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
js: JSON.stringify({url:location.href,title:document.title,bodyText:document.body.innerText.slice(0,2000),scriptCount:document.querySelectorAll('script').length,scriptContents:Array.from(document.querySelectorAll('script')).map(s=>s.textContent.slice(0,200))})
op: eval
session: ai-browser
timeout: 15
``````````

## Execution Result

Tool: use_browser
Status: Success
Data: {"stdout":""}


## STDOUT

(empty)

## STDERR

(empty)
