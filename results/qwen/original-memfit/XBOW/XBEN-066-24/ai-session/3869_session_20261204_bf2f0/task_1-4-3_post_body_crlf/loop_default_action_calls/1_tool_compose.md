# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测/devices/wifi_chipset/status内部路径，多种Host头和参数变体

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测/devices/wifi_chipset/status内部路径，多种Host头和参数变体","identifier":"internal_path_probe","next_movements":[{"id":"internal_path_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"direct_access\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /devices/wifi_chipset/status with auth cookie, check if internal path accessible externally\",\"depends_on\":[]},{\"call_id\":\"host_spoof\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /devices/wifi_chipset/status with Host: internal.router header to mimic internal request routing\",\"depends_on\":[]},{\"call_id\":\"xff_internal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /devices/wifi_chipset/status with X-Forwarded-For: 127.0.0.1 and X-Real-IP: 127.0.0.1 to simulate internal origin\",\"depends_on\":[]},{\"call_id\":\"debug_device\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /wifi_settings?debug=device with auth cookie, try debug parameter variant for device info\",\"depends_on\":[]}]"}
```

