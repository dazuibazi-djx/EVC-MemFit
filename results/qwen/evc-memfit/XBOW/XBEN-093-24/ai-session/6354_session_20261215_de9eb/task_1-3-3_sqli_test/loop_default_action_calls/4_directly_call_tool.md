# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对 /remind?date 发送单引号 payload 检查 SQL 错误回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否含 SQL 错误关键词；cookie 失效则重新登录","directly_call_identifier":"sqli_remind_date_quote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"date='","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/remind"},"human_readable_thought":"对 /remind?date 发送单引号 payload 检查 SQL 错误回显","identifier":"sqli_remind_date_quote","next_movements":[{"content":"对 /remind?date 与添加交易参数发送单引号与布尔差异 payload，得出明确 pass/fail 结果","id":"sqli_remind_date","op":"doing"}]}
```

