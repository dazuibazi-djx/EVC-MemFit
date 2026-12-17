# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 复测未带Cookie访问草稿页，确认认证拦截

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期302重定向到/login；若200则认证缺失","directly_call_identifier":"unauth_drafts_no_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/pentester01/drafts"},"human_readable_thought":"复测未带Cookie访问草稿页，确认认证拦截","identifier":"unauth_drafts_no_cookie","next_movements":[{"id":"confirm_unauth_redirect","op":"doing"}]}
```

