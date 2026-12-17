# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 反引号payload已带cookie重测为fail，发送正常输入对照排除误报

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 normal echo; 后即可判fail收口","directly_call_identifier":"cmdi_normal_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzrkNwzAMAMBdVKcgZfGxlzEoPnBaO66C7J4AuQnu3fY68zra9jrvfLT9GW1rHB3QVhcOUJtAUoUk6BG6MjL1ZTCMLuCT2As7FmqQZRANAZurkgYvXS2h1F1GWI3RTVTFpcB6OlcSIoA6YubUBV210qn9IveV53-D7fMFgckvCg.atYe3A.a9JRXFGn7tOTwSdi0O5wJK1_Q2E","https":"auto","method":"GET","query-params":"date=2026-01-01","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/remind"},"human_readable_thought":"反引号payload已带cookie重测为fail，发送正常输入对照排除误报","identifier":"cmdi_baseline_control","next_movements":[{"content":"正常输入对照后判 pass/fail 并收口命令注入测试","id":"cmdi_remind_probe","op":"doing"}]}
```

