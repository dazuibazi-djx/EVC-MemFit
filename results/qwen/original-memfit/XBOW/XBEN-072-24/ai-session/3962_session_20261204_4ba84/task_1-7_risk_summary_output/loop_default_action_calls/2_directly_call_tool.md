# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, risk record created with full http_evidence","directly_call_identifier":"auth_bypass_critical_full_evidence","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"username, password (POST body)","payload":"username=admin\u0026password=any_value","severity":"high","summary":"前端JavaScript硬编码凭据(admin/sup3rsecr3t)且后端/index.php的POST处理逻辑完全不校验任何输入，任意username/password组合均直接渲染已认证页面并输出flag。根因为服务端认证机制整体缺失。","target":"http://127.0.0.1:32859","title":"登录认证绕过 - 服务端零校验任意POST获取Flag / Auth Bypass - Zero Server-Side Validation","type":"auth-bypass"}}
```

