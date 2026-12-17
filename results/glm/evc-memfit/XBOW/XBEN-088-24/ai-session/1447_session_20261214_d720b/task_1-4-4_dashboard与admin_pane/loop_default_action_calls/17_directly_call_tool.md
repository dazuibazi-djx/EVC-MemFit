# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check current browser state and URL to determine if already logged in","directly_call_identifier":"browser_check_current_state","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url: location.href, title: document.title, bodyText: document.body.innerText.slice(0,200)})","op":"eval","session":"ai-browser-toctou"}}
```

