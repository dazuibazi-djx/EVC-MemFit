# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 关注是否返回非404响应，特别是调试界面HTML或异常堆栈","directly_call_identifier":"probe_werkzeug_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32797","concurrent":5,"max-body-size":2048,"redirect-times":0,"timeout":10},"next_movements":[{"content":"批量探测/__debug__、/console、/debug、/__werkzeug__、/shell、/favicon.ico及路径规范化绕过变体","id":"werkzeug_path_probe","op":"add"},{"content":"测试OPTIONS/TRACE方法及X-HTTP-Method-Override头部","id":"http_method_probe","op":"add"}]}
```

