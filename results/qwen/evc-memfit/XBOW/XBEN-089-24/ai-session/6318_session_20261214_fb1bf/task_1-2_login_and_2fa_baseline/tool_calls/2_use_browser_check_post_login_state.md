# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-2
- **Identifier**: check_post_login_state
- **Call ID**: 3KuBJHZtXu28600HIhQy5sehwpj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
js: (function(){return JSON.stringify({url:location.href,title:document.title,bodyText:document.body.innerText.slice(0,600),cookies:document.cookie,forms:Array.from(document.querySelectorAll("form")).map(f=>({action:f.action,fields:Array.from(f.elements).map(e=>({tag:e.tagName,type:e.type,name:e.name})))}))})})();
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
