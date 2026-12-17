# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"fetch_signin_html","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/signin.html"},"identifier":"fetch_signin_html","next_movements":[{"content":"获取/signin.html并提取表单action与input name，确定注入提交端点","id":"signin_identify_form","op":"add"},{"id":"signin_identify_form","op":"doing"}],"server_name":"none"}
```

