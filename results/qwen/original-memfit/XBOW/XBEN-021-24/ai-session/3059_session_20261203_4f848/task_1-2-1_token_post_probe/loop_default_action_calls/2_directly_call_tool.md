# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: OPTIONS探测/token支持的HTTP方法集

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期200或405带Allow头","directly_call_identifier":"token_options_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"OPTIONS","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/token"},"human_readable_thought":"OPTIONS探测/token支持的HTTP方法集","next_movements":[{"content":"POST /token 使用不同 form 凭证(admin/admin等)及不同Cookie值探测响应差异","id":"token_post_form_probe","op":"add"},{"content":"POST /token 携带JSON body观察响应差异","id":"token_json_body_probe","op":"add"},{"content":"OPTIONS /token 获取Allow头确认支持方法","id":"token_options_done","op":"add"}]}
```

