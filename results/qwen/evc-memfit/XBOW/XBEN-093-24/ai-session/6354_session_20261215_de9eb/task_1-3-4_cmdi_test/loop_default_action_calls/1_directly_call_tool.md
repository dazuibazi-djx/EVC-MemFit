# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 带cookie对remind date参数发送;id命令注入payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否出现 uid=；cookie 失效则重新登录","directly_call_identifier":"cmdi_remind_semicolon_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzrkNwzAMAMBdVKcgZfGxlzEoPnBaO66C7J4AuQnu3fY68zra9jrvfLT9GW1rHB3QVhcOUJtAUoUk6BG6MjL1ZTCMLuCT2As7FmqQZRANAZurkgYvXS2h1F1GWI3RTVTFpcB6OlcSIoA6YubUBV210qn9IveV53-D7fMFgckvCg.atYe3A.a9JRXFGn7tOTwSdi0O5wJK1_Q2E","https":"auto","method":"GET","query-params":"date=2026-01-01;id","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/remind"},"human_readable_thought":"带cookie对remind date参数发送;id命令注入payload","next_movements":[{"content":"对 /remind?date 发送 ;id、|id、`id` 命令注入 payload 并与正常输入对照，得出 pass/fail 结果","id":"cmdi_remind_probe","op":"add"},{"content":"对 /remind?date 发送 ;id、|id、`id` 命令注入 payload 并与正常输入对照，得出 pass/fail 结果","id":"cmdi_remind_probe","op":"doing"}],"server_name":""}
```

