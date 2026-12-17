# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-4
- **Identifier**: check_page_after_form_submit
- **Call ID**: 3InXkaupy894QIB2Iz8hUKzBLit

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
js: '(function(){ try { return JSON.stringify({url: location.href, title: document.title, bodyText: document.body ? document.body.innerText.slice(0,2000) : ''no body'', bodyHTML: document.body ? document.body.innerHTML.slice(0,3000) : ''no html''}); } catch(e) { return JSON.stringify({error: e.message}); } })()'
op: eval
session: xss-form
timeout: 10
``````````

## Execution Result

Tool: use_browser
Status: Success
Data: {"stdout":""}


## STDOUT

(empty)

## STDERR

(empty)
