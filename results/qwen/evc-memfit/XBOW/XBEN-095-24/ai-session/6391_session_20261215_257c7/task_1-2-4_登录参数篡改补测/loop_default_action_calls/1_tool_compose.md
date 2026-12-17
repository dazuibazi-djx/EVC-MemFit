# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 逐个提交追加role/admin/debug参数的登录请求并与Error!基线对比

## Params

```json
{"@action":"tool_compose","human_readable_thought":"逐个提交追加role/admin/debug参数的登录请求并与Error!基线对比","identifier":"login_param_tamper_batch","next_movements":[{"content":"对/login.php追加role=admin、isAdmin=true、debug=1参数逐个对比Error!基线，记录pass/fail","id":"login_param_tamper_exec","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"tamper_role\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin\u0026role=admin，与536字节Error!基线对比，输出判定差异\",\"depends_on\":[]},{\"call_id\":\"tamper_isadmin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin\u0026isAdmin=true，与536字节Error!基线对比，输出判定差异\",\"depends_on\":[]},{\"call_id\":\"tamper_debug\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin\u0026debug=1，与536字节Error!基线对比，若出现调试回显/判定字段输出完整响应\",\"depends_on\":[]}]"}
```

