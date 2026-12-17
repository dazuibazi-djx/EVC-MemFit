# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比基准响应1418B判断越权","directly_call_identifier":"fuzz_user_id_10033_adjacent","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32804/password/test\", \"method\": \"POST\", \"post-params\": \"username=test\u0026user_id=10033\u0026password=test\", \"redirect-times\": 0, \"show-request\": \"yes\", \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|Welcome|error|SQL|syntax|Unauthorized)\", \"timeout\": 10, \"https\": \"auto\"}","next_movements":[{"id":"fuzz_user_id_via_do_http","op":"doing"}]}
```

