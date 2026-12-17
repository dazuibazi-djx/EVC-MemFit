# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 带 base-url 重发调试台资源探测，验证拦截是否生效

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回 JS 内容说明调试台拦截生效；405/404 则工具 query 处理或调试台路径有问题","directly_call_identifier":"debugger_resource_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"带 base-url 重发调试台资源探测，验证拦截是否生效","identifier":"debugger_resource_probe","next_movements":[{"id":"eval_probe_corrected","op":"doing"}]}
```

