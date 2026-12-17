# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试无空格/斜杠分隔的可执行标签payload绕过过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证含属性可执行标签是否绕过过滤触发XSS","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"测试无空格/斜杠分隔的可执行标签payload绕过过滤","identifier":"test_executable_tags_xss","next_movements":[{"id":"test_executable_tags_with_attrs","op":"doing"}]}
```

