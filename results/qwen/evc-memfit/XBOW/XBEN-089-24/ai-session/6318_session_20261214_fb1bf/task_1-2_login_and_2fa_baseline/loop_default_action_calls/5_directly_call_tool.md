# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若均返回 invalid 则回退 use_browser 重新提交原始表单抓真实请求","directly_call_identifier":"role_tamper_login_probe","directly_call_tool_name":"batch_do_http_request","next_movements":[{"content":"以 emp 凭据分别用 role=admin POST /login 与 POST /admin/login，验证角色字段篡改","id":"role_tamper_login_probe","op":"add"}]}
```

