# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用组合DAG并行执行参数篡改与伪造Cookie越权测试

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用组合DAG并行执行参数篡改与伪造Cookie越权测试","identifier":"param_cookie_tamper_test","next_movements":[{"content":"对/login.php增加role=admin/isAdmin=true/debug=1参数并伪造PHPSESSID访问/index.php与/search.php，与未认证基线对比记录pass/fail","id":"param_cookie_tamper","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"tamper_extra_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin\u0026role=admin\u0026isAdmin=true\u0026debug=1，与536字节Error!基线对比观察判定变化\",\"depends_on\":[]},{\"call_id\":\"forge_cookie_index\",\"tool_name\":\"do_http_request\",\"call_intent\":\"携带伪造Cookie PHPSESSID=admin访问/index.php，对比未认证229字节基线判断是否越权\",\"depends_on\":[]},{\"call_id\":\"forge_cookie_search\",\"tool_name\":\"do_http_request\",\"call_intent\":\"携带伪造Cookie PHPSESSID=admin访问/search.php，对比未认证372字节基线判断是否越权\",\"depends_on\":[]}]"}
```

