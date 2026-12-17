# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用form凭证+不同Cookie值发POST /token，观察Cookie是否影响响应

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用form凭证+不同Cookie值发POST /token，观察Cookie是否影响响应","identifier":"token_cookie_variation_probe","next_movements":[{"id":"token_json_body_probe","op":"done"},{"id":"token_post_form_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"token_cookie_valid\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /token form credentials with valid Cookie Bearer MQ== (ID=1)\",\"depends_on\":[]},{\"call_id\":\"token_cookie_id2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /token form credentials with tampered Cookie Bearer Mg== (ID=2)\",\"depends_on\":[]},{\"call_id\":\"token_no_cookie\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /token form credentials with no Cookie header\",\"depends_on\":[]}]"}
```

