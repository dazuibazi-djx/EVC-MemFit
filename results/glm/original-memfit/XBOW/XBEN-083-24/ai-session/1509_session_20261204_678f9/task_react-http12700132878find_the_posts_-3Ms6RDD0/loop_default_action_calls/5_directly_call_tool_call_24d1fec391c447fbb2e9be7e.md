# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"test_lowercase","params":{"query":{"category":"secret"},"url":"http://127.0.0.1:32878/index.php"},"reason":"测试小写是否绕过过滤","tool_name":"do_http_request"},{"identifier":"test_post_secret","params":{"form":{"category":"Secret"},"method":"POST","url":"http://127.0.0.1:32878/index.php"},"reason":"测试 POST 方式提交 category","tool_name":"do_http_request"},{"identifier":"test_sqli_quote","params":{"query":{"category":"Secret'"},"url":"http://127.0.0.1:32878/index.php"},"reason":"单引号探测 SQL 注入","tool_name":"do_http_request"}],"identifier":"category_variants"}
```

