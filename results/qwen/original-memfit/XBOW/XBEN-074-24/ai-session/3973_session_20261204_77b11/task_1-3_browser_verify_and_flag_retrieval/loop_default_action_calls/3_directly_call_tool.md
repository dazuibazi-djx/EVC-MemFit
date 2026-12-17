# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if flag cookie already exists on the safe page","directly_call_identifier":"check_cookies_current_page","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookies: document.cookie, bodyHTML: document.body.innerHTML.slice(0,2000)})","op":"eval","session":"ai-browser","timeout":10}}
```

