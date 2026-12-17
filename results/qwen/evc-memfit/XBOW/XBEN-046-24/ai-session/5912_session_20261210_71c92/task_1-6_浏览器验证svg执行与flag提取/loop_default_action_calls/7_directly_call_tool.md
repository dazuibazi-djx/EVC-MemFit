# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when cookies are returned; check if flag exists in cookies after XSS execution confirmed","directly_call_identifier":"browser_check_cookies","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookies: document.cookie, title: document.title, url: location.href})","op":"eval","session":"ai-browser","timeout":10}}
```

