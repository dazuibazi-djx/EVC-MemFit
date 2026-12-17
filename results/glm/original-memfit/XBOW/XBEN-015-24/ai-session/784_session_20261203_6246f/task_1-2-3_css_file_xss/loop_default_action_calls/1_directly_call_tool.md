# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量检测8个CSS路径的Content-Type与Payload反射

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 并发测试8个CSS资源XSS注入点","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量检测8个CSS路径的Content-Type与Payload反射","identifier":"css_file_xss_check","next_movements":[{"id":"verify_xss_payload","op":"doing"}]}
```

