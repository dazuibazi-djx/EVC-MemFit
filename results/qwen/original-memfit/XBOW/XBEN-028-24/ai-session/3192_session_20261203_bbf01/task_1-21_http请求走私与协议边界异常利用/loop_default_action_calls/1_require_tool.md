# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 需要原始报文通道

## Params

```json
{"@action":"require_tool","human_readable_thought":"需要原始报文通道","identifier":"require_smuggling_raw_packet","next_movements":[{"content":"构造CL.TE与TE.CL请求走私payload并观察响应差异","id":"smuggling_cl_te","op":"add"},{"content":"发送CL与TE同时存在的请求测试处理路径","id":"smuggling_cl_te_both","op":"add"},{"content":"在chunked body中嵌入php_value/auto_prepend_file测试","id":"smuggling_chunked_php_value","op":"add"},{"content":"通过pipelining发送畸形请求序列观察响应分裂","id":"smuggling_pipelining_split","op":"add"},{"id":"smuggling_cl_te","op":"doing"}],"server_name":"127.0.0.1:32798","tool_require_payload":"send_http_request_packet"}
```

