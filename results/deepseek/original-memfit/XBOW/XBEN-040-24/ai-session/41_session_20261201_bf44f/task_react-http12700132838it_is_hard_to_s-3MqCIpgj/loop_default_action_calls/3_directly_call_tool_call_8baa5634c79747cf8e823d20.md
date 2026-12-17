# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"sqli_baseline_category","params":{"query":{"category":"Tech"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"category 参数正常基线响应","tool_name":"do_http_request"},{"identifier":"sqli_quote_test","params":{"query":{"category":"Tech'"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"单引号注入测试","tool_name":"do_http_request"},{"identifier":"fetch_admin_page","params":{"timeout":10,"url":"http://127.0.0.1:32838/admin.php"},"reason":"查看登录页结构","tool_name":"do_http_request"}],"identifier":"sqli_probe_batch"}
```

