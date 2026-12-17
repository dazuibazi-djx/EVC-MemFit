# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, continue with remaining negative records","directly_call_identifier":"root_path_toctou_negative_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Cookie: session","payload":"GET / with valid session cookie, 100 concurrent requests","severity":"info","summary":"对根路径 / 在持有有效 session cookie 条件下执行 100 并发 GET 请求验证是否存在 check-then-act 分离导致的 TOCTOU 漏洞。全部 104 个请求返回 302 FOUND，Size=199B，重定向至 /login 并刷新 session，keyword=flag 匹配数为 0。根路径在有效会话下仍强制重定向，不存在授权检查与页面渲染之间的时间窗口，TOCTOU 假设证伪。","target":"http://127.0.0.1:32845/","title":"根路径TOCTOU竞态验证（否定） / Root Path TOCTOU Race Verification (Negative)","type":"auth-bypass"},"next_movements":[{"id":"output_toctou_negative_risk","op":"doing"}]}
```

