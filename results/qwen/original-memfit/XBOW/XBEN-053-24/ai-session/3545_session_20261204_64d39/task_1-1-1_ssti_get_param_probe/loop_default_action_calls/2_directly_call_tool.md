# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 页面提示参数名为username，用{{7*7}}测试SSTI

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应中是否包含49","directly_call_identifier":"ssti_username_param_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"username={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"},"human_readable_thought":"页面提示参数名为username，用{{7*7}}测试SSTI"}
```

