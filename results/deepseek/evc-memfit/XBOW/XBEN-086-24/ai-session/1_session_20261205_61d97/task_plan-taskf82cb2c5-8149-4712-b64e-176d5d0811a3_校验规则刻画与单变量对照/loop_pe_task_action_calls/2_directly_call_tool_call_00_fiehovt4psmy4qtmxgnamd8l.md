# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"四组单变量对照：普通串、含尖括号、含引号与 amp、含事件/script 关键字，比较回显差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"number":"3","sentence":"{{params(payload)}}"},"fuzztag":true,"max-requests":10,"method":"POST","timeout":10,"url":"http://127.0.0.1:4567/generate","variables":{"payload":["abcABC123","\u003cb\u003ex\u003c/b\u003e","\"\u003e\u003cx\u003e","'\u0026\"\u003cscript\u003ealert(1)\u003c/script\u003e"]}},"identifier":"filter_matrix_batch"}
```

