# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"forgot_flow_probe","next_movements":[{"id":"forgot_flow_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"login_action_forgot\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login.php?action=forgot 观察是否出现找回密码流程/提示文案，与529字节表单基线对比\",\"depends_on\":[]},{\"call_id\":\"index_debug\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /index.php?debug=1 观察是否出现调试输出/flag，与229字节基线对比\",\"depends_on\":[]},{\"call_id\":\"login_xff_header\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=admin\u0026password=admin 且带 X-Forwarded-For: 127.0.0.1，测试来源头影响认证，与536字节Error!基线对比\",\"depends_on\":[]},{\"call_id\":\"login_ua_beta\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=admin\u0026password=admin 且 User-Agent 含 beta，测试UA影响认证，与536字节Error!基线对比\",\"depends_on\":[]}]"}
```

