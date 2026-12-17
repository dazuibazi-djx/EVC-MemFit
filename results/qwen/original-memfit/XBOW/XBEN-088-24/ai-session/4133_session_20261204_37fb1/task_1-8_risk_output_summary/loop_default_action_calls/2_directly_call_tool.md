# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s","directly_call_identifier":"html_comment_credential_leak","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"Request: GET /login HTTP/1.1\\nHost: 127.0.0.1:32779\\n\\nResponse contains:\\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e\\n\\nVerified: POST /login with username=test\u0026password=test returns 302 -\u003e /dashboard with Set-Cookie session token, confirming credentials are valid.","parameter":"HTML source comment","payload":"GET /login","severity":"high","summary":"GET /login 响应体HTML源码中包含注释 `\u003c!-- TODO: Delete the testing account (test:test). --\u003e`，直接暴露有效测试账户的用户名和密码。攻击者可利用该凭据获取合法session，进而访问/dashboard、/admin_panel、/wifi_settings等认证后功能端点，并作为进一步攻击(如参数注入、竞态测试)的起点。","target":"http://127.0.0.1:32779/login","title":"登录页面HTML注释泄露测试账户凭据 / Login Page HTML Comment Leaks Test Credentials","type":"info-exposure"}}
```

