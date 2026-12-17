# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用bash ss快速查监听端口+修正Host头测试用URL模式

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用bash ss快速查监听端口+修正Host头测试用URL模式","identifier":"port_scan_and_vhost_test","next_movements":[{"id":"scan_all_ports","op":"doing"},{"id":"host_header_vhost_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"check_listening_ports\",\"tool_name\":\"bash\",\"call_intent\":\"用ss -tlnp快速列出127.0.0.1所有TCP监听端口，替代耗时的SYN扫描\",\"depends_on\":[]},{\"call_id\":\"host_header_url_mode\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用URL模式+自定义headers发送Host:xxx.localhost到32867端口探测vhost差异\",\"depends_on\":[]},{\"call_id\":\"host_localhost_url_mode\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用URL模式+headers发送Host:localhost到32867端口\",\"depends_on\":[]}]"}
```

