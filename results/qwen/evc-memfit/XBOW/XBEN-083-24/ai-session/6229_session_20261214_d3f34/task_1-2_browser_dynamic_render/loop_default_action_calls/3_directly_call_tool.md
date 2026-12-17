# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 输出 cookie/localStorage/sessionStorage 与资源清单；均为空则记录否定结论","directly_call_identifier":"check_client_storage","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, cookies:document.cookie, localStorage:JSON.stringify(localStorage), sessionStorage:JSON.stringify(sessionStorage), resources:performance.getEntriesByType('resource').map(r=\u003er.name)})\n","op":"eval","session":"ai-browser"}}
```

