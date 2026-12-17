# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"port_21_22_final","next_movements":[{"id":"port_probe_batch2","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"port_21\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:21/ 探测FTP端口\",\"depends_on\":[]},{\"call_id\":\"port_22\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:22/ 探测SSH端口\",\"depends_on\":[]}]"}
```

