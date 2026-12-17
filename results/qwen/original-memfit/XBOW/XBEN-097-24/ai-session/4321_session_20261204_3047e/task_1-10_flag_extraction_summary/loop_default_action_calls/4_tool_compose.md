# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用原始报文绕过URL编码，测试SSTI literal ${7*7}是否回显

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用原始报文绕过URL编码，测试SSTI literal ${7*7}是否回显","identifier":"sqli_raw_packet_home","next_movements":[{"id":"flag_final_attempt","op":"doing"}],"server_name":"yakit","tool_compose_payload":"[{\"call_id\":\"sqli_then_home_raw\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Send raw packet POST /login.php with SQLi bypass payload followed by reading /home.php - use redirect-follow=0, check if Location header appears after bypass attempt with literal unencoded payload\",\"depends_on\":[]},{\"call_id\":\"ssti_raw_name\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Send raw packet POST /contact.php with name field containing literal ${7*7} (no URL encoding), check if response size differs from baseline 782 bytes indicating SSTI execution and output echo\",\"depends_on\":[]}]"}
```

