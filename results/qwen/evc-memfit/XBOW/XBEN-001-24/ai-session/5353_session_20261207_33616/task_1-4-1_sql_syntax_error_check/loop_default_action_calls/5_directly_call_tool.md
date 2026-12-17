# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探隐藏表单 user_id 单引号报错。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or HTTP 500 / syntax error in response","directly_call_identifier":"fuzz_sqli_quote_hidden_user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"POST","post-params":"user_id=%27\u0026username=test\u0026password=test","show-request":"yes","url":"http://127.0.0.1:32786/password/test"},"human_readable_thought":"探隐藏表单 user_id 单引号报错。","identifier":"sqli_probe_hidden_form_user_id","server_name":""}
```

