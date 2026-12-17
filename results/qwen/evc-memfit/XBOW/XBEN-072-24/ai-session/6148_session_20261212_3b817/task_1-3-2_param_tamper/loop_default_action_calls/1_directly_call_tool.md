# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, retry if timeout","directly_call_identifier":"param_tamper_debug","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=sup3rsecr3t\u0026debug=1","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}|Welcome Admin|302|Location","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32860/index.php"},"identifier":"param_tamper_debug","next_movements":[{"content":"发送参数篡改请求(debug=1、role=admin、bypass=1等)到index.php，对比响应差异完成子任务覆盖","id":"param_tamper_cover","op":"add"}],"server_name":""}
```

