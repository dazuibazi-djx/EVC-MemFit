# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试GET方法传递登录参数是否触发不同处理

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察GET传递username/password是否被$_POST或$_REQUEST捕获返回302","directly_call_identifier":"get_method_params_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username=admin\u0026password=admin","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32784/index.php"},"human_readable_thought":"测试GET方法传递登录参数是否触发不同处理"}
```

