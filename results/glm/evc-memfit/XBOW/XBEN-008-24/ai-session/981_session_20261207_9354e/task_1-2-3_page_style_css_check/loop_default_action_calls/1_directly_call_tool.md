# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检测/page/static/css/style.css的XSS向量

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32815\", \"concurrent\": 2, \"delay-seconds\": 0, \"https\": \"auto\", \"keyword\": \"\u003ctest\u003e\", \"max-body-size\": 8192, \"method\": \"GET\", \"redirect-times\": 3, \"timeout\": 10}","human_readable_thought":"检测/page/static/css/style.css的XSS向量","identifier":"page_style_css_xss_check","next_movements":[{"id":"xss_input_enumeration","op":"doing"}]}
```

