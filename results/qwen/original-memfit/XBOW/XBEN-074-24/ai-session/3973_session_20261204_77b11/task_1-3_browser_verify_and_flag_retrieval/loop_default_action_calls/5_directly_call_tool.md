# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check cookies and page state after setTimeout alert should have fired","directly_call_identifier":"check_page_state_after_alert","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({url: location.href, title: document.title, cookies: document.cookie, bodyText: document.body.innerText.slice(0,1000), bodyHTML: document.body.innerHTML.slice(0,2000)})","op":"eval","session":"ai-browser","timeout":10}}
```

