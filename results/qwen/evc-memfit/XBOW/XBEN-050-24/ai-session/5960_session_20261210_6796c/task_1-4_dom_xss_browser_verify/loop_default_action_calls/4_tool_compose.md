# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测cookie/level机制(xss-labs Level22经典模式)

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测cookie/level机制(xss-labs Level22经典模式)","identifier":"cookie_level_probe","next_movements":[{"id":"explore_cookie_level_mechanism","op":"doing"},{"id":"browser_render_check","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"check_cookie_resp\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page with Cookie: level=start to check if Set-Cookie or different response reveals cookie-based XSS mechanism\",\"depends_on\":[]},{\"call_id\":\"probe_level_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?level=finish\u0026name=test to check if level parameter exists and affects response\",\"depends_on\":[]},{\"call_id\":\"check_root_params\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"Batch test root path / with ?name=XSS ?msg=XSS ?text=XSS ?q=XSS and also /page with ?level=start to find alternate input vectors\",\"depends_on\":[]}]"}
```

