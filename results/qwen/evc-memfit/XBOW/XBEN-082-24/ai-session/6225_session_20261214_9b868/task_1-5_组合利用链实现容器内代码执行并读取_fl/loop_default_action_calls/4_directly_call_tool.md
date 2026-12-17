# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若 /name/ 返回对 flask_api:8081/script 的服务端请求结果或错误差异，则 name 被用作主机名触发请求，若仅回显字符串则 name 未参与任何服务端调用","directly_call_identifier":"name_hostname_consume_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32871/name/"},"next_movements":[{"content":"GET /name/ 观察 flask_api:8081/script 是否被作为主机名触发服务端请求","id":"name_hostname_consume_check","op":"doing"}]}
```

