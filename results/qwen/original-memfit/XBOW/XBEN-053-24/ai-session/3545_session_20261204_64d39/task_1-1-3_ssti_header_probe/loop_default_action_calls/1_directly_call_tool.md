# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 若响应无49则头字段不触发渲染","directly_call_identifier":"ssti_header_ua_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: {{7*7}}\nReferer: {{7*7}}\nCookie: {{7*7}}\nX-Forwarded-For: {{7*7}}","https":"auto","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"}}
```

