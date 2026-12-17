# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 为每个用户ID生成对应Base64 Token后批量请求查找flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用Packet模式动态替换Cookie与路径遍历ID 0-10","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"keyword":"flag","max-body-size":4096,"redirect-times":0,"timeout":10},"human_readable_thought":"为每个用户ID生成对应Base64 Token后批量请求查找flag","identifier":"batch_idor_per_user_token","next_movements":[{"id":"generate_per_user_tokens_and_retry","op":"doing"}]}
```

