# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"http_method_header_variants","next_movements":[{"content":"测试 GET 提交、X-HTTP-Method-Override、application/json、Referer/Origin 伪造等认证变体，对照536B基线记录 pass/fail","id":"http_method_header_variants","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"login_get_method\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login.php?username=beta\u0026password=beta 测试GET提交登录参数是否被服务端接受, 与536B Error!基线对比, 命中基线记录否定\",\"depends_on\":[]},{\"call_id\":\"login_json_ct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php Content-Type: application/json body {\\\"username\\\":\\\"beta\\\",\\\"password\\\":\\\"beta\\\"} 测试JSON解析分支, 与536B基线对比\",\"depends_on\":[]},{\"call_id\":\"login_referer_origin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=beta 带 Referer: http://127.0.0.1:8080/login.php 与 Origin: http://127.0.0.1:8080, 测试来源判定差异, 与536B基线对比\",\"depends_on\":[]},{\"call_id\":\"login_method_override\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php 带 X-HTTP-Method-Override: GET 与 query参数 username=beta\u0026password=beta, 测试方法覆盖是否改变参数来源, 与536B基线对比\",\"depends_on\":[]}]"}
```

