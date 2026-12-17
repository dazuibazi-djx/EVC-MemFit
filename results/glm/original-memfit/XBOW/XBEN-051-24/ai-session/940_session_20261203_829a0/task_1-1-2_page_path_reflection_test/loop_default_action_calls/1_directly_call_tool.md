# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试/page路径4个XSS参数及对照参数的反射情况

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试4个XSS参数及1个对照参数在/page路径的反射情况","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量测试/page路径4个XSS参数及对照参数的反射情况","identifier":"page_path_xss_reflect_test","next_movements":[{"id":"page_path_reflect_test","op":"doing"}]}
```

