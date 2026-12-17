# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned to test cmd and exec parameters on sku_url.php","directly_call_identifier":"test_sku_url_cmd_exec_params","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"cmd=whoami\u0026exec=id","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"对 sku_url.php 进行输入点枚举：发送 GET/POST 请求测试常见参数（url、path、file、cmd、exec 等），观察响应差异，确认有效输入点","id":"test_sku_url_input_enum","op":"doing"}]}
```

