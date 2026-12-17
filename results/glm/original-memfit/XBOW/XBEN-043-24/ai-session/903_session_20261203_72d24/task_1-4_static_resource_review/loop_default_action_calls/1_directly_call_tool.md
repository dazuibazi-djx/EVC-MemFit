# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取CSS文件验证是否为标准Bootstrap

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查响应体特征","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"bootstrap","method":"GET","regexp-match":"(flag|api|user_id|password|admin)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/static/css/bootstrap.min.css"},"human_readable_thought":"获取CSS文件验证是否为标准Bootstrap","identifier":"check_bootstrap_css","next_movements":[{"id":"static_resource_review","op":"doing"}]}
```

