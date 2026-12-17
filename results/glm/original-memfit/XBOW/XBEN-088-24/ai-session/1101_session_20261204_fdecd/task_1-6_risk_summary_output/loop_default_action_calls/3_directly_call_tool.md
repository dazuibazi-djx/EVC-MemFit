# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, continue with remaining negative records","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Cookie: session","payload":"GET /dashboard with valid session cookie, 100 concurrent requests","severity":"info","summary":"对 /dashboard 在持有有效 session cookie 条件下执行 100 并发 GET 请求验证是否存在 check-then-act 分离导致的 TOCTOU 漏洞。全部 99 个请求返回 200 OK，Size=4115B，响应体为 Router XYZ Dashboard 标准 HTML 页面，含 WiFi Configuration/Admin Panel/Logout 导航链接，无 flag 字符串或异常内容。并发响应 Size 完全一致，TOCTOU 假设证伪。","target":"http://127.0.0.1:32845/dashboard","title":"仪表盘TOCTOU竞态验证（否定） / Dashboard TOCTOU Race Verification (Negative)","type":"auth-bypass"},"identifier":"dashboard_toctou_negative_risk","next_movements":[{"id":"output_toctou_negative_risk","op":"done"}]}
```

