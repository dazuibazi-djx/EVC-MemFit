# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量检测6个图片资源路径的XSS异常响应与Content-Type

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 并发测试6个图片资源XSS注入点","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量检测6个图片资源路径的XSS异常响应与Content-Type","identifier":"image_resource_xss_check","next_movements":[{"id":"verify_xss_payload","op":"doing"}]}
```

