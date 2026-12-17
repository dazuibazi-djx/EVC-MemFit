# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用新密码hacked登录验证堆叠注入是否生效

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若登录成功重定向至/dashboard则确认UPDATE生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32804/\", \"method\": \"POST\", \"post-params\": \"username=test\u0026password=hacked\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"keyword\": \"flag\", \"regexp-match\": \"(flag\\\\{|dashboard|Welcome|Incorrect|error)\", \"https\": \"auto\"}","human_readable_thought":"用新密码hacked登录验证堆叠注入是否生效","identifier":"verify_stacked_query_login","next_movements":[{"id":"verify_stacked_query_effect","op":"doing"}]}
```

