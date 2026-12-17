# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取xss11.css分析CSS注入向量

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32825\", \"method\": \"GET\", \"concurrent\": 2, \"timeout\": 10, \"max-body-size\": 8192}","human_readable_thought":"读取xss11.css分析CSS注入向量","identifier":"fetch_xss11_css_content","next_movements":[{"id":"analyze_css_xss_vector","op":"doing"}]}
```

