# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 响应维持200/340基线则继续SLEEP时间型探测","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=article' AND '1'='2","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"identifier":"search_sqli_false_probe","next_movements":[{"content":"sku_search.php 注入差分判定：恒假与SLEEP时间型探测收尾","id":"search_sqli_diff_1_2_1","op":"doing"}]}
```

