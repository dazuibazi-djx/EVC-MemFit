# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if root / renders query params into script/template context; keyword '49' to detect SSTI","directly_call_identifier":"root_ssti_query_params","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"GET","query-params":"q={{7*7}}\u0026search={{7*7}}\u0026name={{7*7}}\u0026greeting={{7*7}}\u0026js={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/"}}
```

