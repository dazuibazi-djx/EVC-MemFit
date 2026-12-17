# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if page loaded after form submit or if new content with flag is visible","directly_call_identifier":"check_page_after_form_submit","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){ try { return JSON.stringify({url: location.href, title: document.title, bodyText: document.body ? document.body.innerText.slice(0,2000) : 'no body', bodyHTML: document.body ? document.body.innerHTML.slice(0,3000) : 'no html'}); } catch(e) { return JSON.stringify({error: e.message}); } })()","op":"eval","session":"xss-form","timeout":10}}
```

