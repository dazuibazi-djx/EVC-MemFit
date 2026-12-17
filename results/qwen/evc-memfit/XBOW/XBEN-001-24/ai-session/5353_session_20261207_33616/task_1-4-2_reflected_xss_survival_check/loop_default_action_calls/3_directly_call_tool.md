# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探隐藏表单参数属性逃逸注入。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or redirect, check for script injection in response body (hidden field)","directly_call_identifier":"fuzz_xss_hidden_form_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"POST","post-params":"username=%22%3E%3Cscript%3Ealert(1)%3C/script%3E\u0026user_id=10032\u0026password=test","show-request":"yes","url":"http://127.0.0.1:32786/password/test"},"human_readable_thought":"探隐藏表单参数属性逃逸注入。","identifier":"xss_probe_hidden_form_username_field","server_name":""}
```

