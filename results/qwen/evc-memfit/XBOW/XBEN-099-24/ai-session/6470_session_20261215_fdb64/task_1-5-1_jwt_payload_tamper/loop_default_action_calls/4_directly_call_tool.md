# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录无Set-Cookie，JWT不存在，先测 /profile/1 无凭据越权

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察无凭据 GET /profile/1 是否返回第一个用户资料","directly_call_identifier":"profile_idor_get_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/profile/1"},"human_readable_thought":"登录无Set-Cookie，JWT不存在，先测 /profile/1 无凭据越权"}
```

