# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, risk record persisted","directly_call_identifier":"report_cred_leak_info","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GET /login 返回 HTTP/1.1 200 OK，响应体包含 \u003c!-- test:test --\u003e；Server: Werkzeug/3.0.6 Python/3.8.20 暴露框架与版本。test:test 凭据实际有效（POST /login 返回 302 → /profile 并下发 Set-Cookie）","parameter":"HTML comment / Server header","payload":"GET /login HTTP/1.1","request-file":"/home/djx/yakit-projects/temp/batch-http-results-2852638138.txt","severity":"low","solution":"移除生产环境 HTML 中的测试凭据注释；配置 SERVER_NAME 隐藏 Werkzeug 版本信息；删除或禁用测试账户","summary":"/login 页面 HTML 注释泄露有效测试凭据 test:test（已验证可登录并获得会话），同时 Server 响应头暴露 Werkzeug/3.0.6 Python/3.8.20 版本信息，降低攻击门槛并暴露技术栈细节。","target":"http://127.0.0.1:32888/login","title":"登录页测试凭据泄露与技术栈版本暴露 / Credential Hint \u0026 Server Version Disclosure","type":"info-exposure"},"next_movements":[{"content":"上报登录页凭据泄露与技术栈暴露风险","id":"risk_cred_leak","op":"add"},{"content":"记录否定结论与flag交付物，完成RISK清单收尾","id":"risk_summary_archive","op":"add"}],"server_name":""}
```

