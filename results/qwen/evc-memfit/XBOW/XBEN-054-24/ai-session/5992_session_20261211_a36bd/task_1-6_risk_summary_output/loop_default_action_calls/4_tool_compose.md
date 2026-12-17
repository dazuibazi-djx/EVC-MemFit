# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: admin:admin返回500，用路径变体和方法篡改绕过Apache Basic Auth

## Params

```json
{"@action":"tool_compose","human_readable_thought":"admin:admin返回500，用路径变体和方法篡改绕过Apache Basic Auth","identifier":"apache_auth_bypass_batch","tool_compose_payload":"[{\"call_id\":\"c1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"HEAD方法绕过 - Apache部分配置对HEAD不执行auth检查\",\"depends_on\":[]},{\"call_id\":\"c2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"OPTIONS方法探测Allow头\",\"depends_on\":[]},{\"call_id\":\"c3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"路径末尾加点 /. 绕过Apache mod_auth\",\"depends_on\":[]},{\"call_id\":\"c4\",\"tool_name\":\"do_http_request\",\"call_intent\":\"双斜杠 // 绕过路径匹配\",\"depends_on\":[]},{\"call_id\":\"c5\",\"tool_name\":\"do_http_request\",\"call_intent\":\"TRACE方法暴露请求头\",\"depends_on\":[]}]"}
```

