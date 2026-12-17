# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试4个XSS参数及1个对照参数在根路径的反射情况","directly_call_identifier":"root_path_xss_params_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"keyword":"XSS","max-body-size":4096,"method":"GET","timeout":10},"next_movements":[{"id":"root_path_reflect_test","op":"doing"}]}
```

