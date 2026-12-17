# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探 username 参数 SQL 报错。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or HTTP 500 / syntax error in response","directly_call_identifier":"fuzz_sqli_quote_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test'\u0026password=test","show-request":"yes","url":"http://127.0.0.1:32786/"},"human_readable_thought":"探 username 参数 SQL 报错。","identifier":"sqli_probe_login_form_username","server_name":""}
```

