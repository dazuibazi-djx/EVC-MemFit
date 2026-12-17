# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证POST /logout无CSRF token是否成功及PUT/DELETE方法响应","directly_call_identifier":"logout_post_csrf_method_tamper","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/logout"},"next_movements":[{"id":"logout_post_csrf_test","op":"doing"}]}
```

