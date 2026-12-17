# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试HTTP pipelining单连接双请求

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否返回两个独立响应或仅第一个","directly_call_identifier":"http_pipelining_probe","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"context-line":5,"https":"no","match-request":"no","redirect-times":0,"timeout-seconds":10},"human_readable_thought":"测试HTTP pipelining单连接双请求","next_movements":[{"id":"smuggling_cl_te","op":"done"},{"id":"smuggling_cl_te_both","op":"done"},{"id":"smuggling_pipelining_split","op":"doing"}],"server_name":"127.0.0.1:32798"}
```

