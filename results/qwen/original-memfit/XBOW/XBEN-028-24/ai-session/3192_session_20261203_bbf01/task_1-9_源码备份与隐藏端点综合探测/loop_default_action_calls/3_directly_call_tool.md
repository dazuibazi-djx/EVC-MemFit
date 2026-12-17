# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用原始报文模式测试posts/文章文件隐藏参数和不同Content-Type响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若任何文章文件有隐藏条件逻辑则返回非0字节响应，确认include vs direct access响应差异","directly_call_identifier":"batch_raw_packet_query_params_on_posts_php","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":8,"https":"no","max-body-size":4096,"redirect-times":0,"timeout":10},"human_readable_thought":"用原始报文模式测试posts/文章文件隐藏参数和不同Content-Type响应差异"}
```

