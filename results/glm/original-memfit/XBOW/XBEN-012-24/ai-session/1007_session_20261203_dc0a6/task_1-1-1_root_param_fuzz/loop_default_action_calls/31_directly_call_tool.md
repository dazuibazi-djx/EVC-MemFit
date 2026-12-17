# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_identifier":"xss_css_and_svg_animate","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32825\", \"concurrent\": 6, \"delay-seconds\": 0, \"https\": \"auto\", \"keyword\": \"XSS\", \"max-body-size\": 4096, \"method\": \"GET\", \"redirect-times\": 3, \"timeout\": 10}","next_movements":[{"id":"try_non_alert_xss_sink","op":"doing"}]}
```

