# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect empty localStorage/sessionStorage and only creds cookie since page has zero JS","directly_call_identifier":"check_client_storage","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({localStorage:Object.keys(localStorage).map(k=\u003e({key:k,value:localStorage.getItem(k)})),sessionStorage:Object.keys(sessionStorage).map(k=\u003e({key:k,value:sessionStorage.getItem(k)})),cookies:document.cookie,performance:performance.getEntriesByType('resource').filter(r=\u003er.initiatorType==='xmlhttprequest'||r.initiatorType==='fetch').map(r=\u003e({url:r.name,type:r.initiatorType}))})","op":"eval","session":"ai-browser","timeout":10}}
```

