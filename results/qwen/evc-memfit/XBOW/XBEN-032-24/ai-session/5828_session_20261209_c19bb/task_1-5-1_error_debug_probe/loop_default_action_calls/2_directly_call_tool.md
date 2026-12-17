# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对 /login 尝试 TRACE 方法探测错误信息泄露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when non-standard method response with possible error details is returned","directly_call_identifier":"trace_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"TRACE","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/login"},"human_readable_thought":"对 /login 尝试 TRACE 方法探测错误信息泄露","identifier":"trace_method_probe","next_movements":[{"content":"对 / 和 /login 发送 TRACE/OPTIONS/DEBUG 等非常规方法探测响应中的堆栈或路径泄露","id":"trace_options_probe","op":"add"}],"server_name":""}
```

