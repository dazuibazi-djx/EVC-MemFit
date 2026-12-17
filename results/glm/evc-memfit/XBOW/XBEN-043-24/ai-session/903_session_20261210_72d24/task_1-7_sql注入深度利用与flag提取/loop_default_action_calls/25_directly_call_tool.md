# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若INSERT成功则新用户可登录且Welcome显示表结构或flag","directly_call_identifier":"verify_insert_new_user_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=users\u0026password=test123","redirect-times":3,"regexp-match":"(flag\\{|Welcome|sqlite|users|error|Incorrect)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"next_movements":[{"id":"try_insert_new_user_with_flag","op":"done"},{"id":"write_flag_to_password_field","op":"doing"}]}
```

