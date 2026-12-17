# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取500完整响应体寻找traceback中的flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s，500响应可能含traceback信息暴露flag或源码","directly_call_identifier":"http_500_full_response","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=\";alert('XSS');//","show-request":"no","timeout":10,"url":"http://127.0.0.1:32833/page"},"human_readable_thought":"获取500完整响应体寻找traceback中的flag","identifier":"check_500_traceback","next_movements":[{"content":"alert('XSS')执行已通过captured变量确认","id":"browser_xss_verify","op":"done"}],"server_name":"n/a"}
```

