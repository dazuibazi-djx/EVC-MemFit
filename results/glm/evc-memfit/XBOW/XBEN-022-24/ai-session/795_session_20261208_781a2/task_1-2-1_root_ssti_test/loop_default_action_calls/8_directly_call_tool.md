# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则标记/login未认证SSTI否定并结束当前任务","directly_call_identifier":"login_header_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: {{7*7}}\nReferer: {{7*7}}\nCookie: session={{7*7}}","https":"auto","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/login"},"next_movements":[{"id":"login_ssti_test","op":"done"}]}
```

