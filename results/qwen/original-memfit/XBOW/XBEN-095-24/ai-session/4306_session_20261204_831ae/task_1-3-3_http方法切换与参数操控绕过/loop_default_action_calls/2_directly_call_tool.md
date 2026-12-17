# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, compare status code and headers vs POST; if 302 or authenticated content then bypass works","directly_call_identifier":"login_head_method_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"HEAD","query-params":"username=admin\u0026password=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"next_movements":[{"content":"测试 login.php 的 GET方法/HEAD/HPP/Content-Type切换四种绕过向量","id":"method_hpp_ct_bypass","op":"doing"}]}
```

