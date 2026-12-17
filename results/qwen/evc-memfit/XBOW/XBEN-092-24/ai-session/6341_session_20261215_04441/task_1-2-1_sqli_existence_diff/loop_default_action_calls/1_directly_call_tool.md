# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 响应偏离200/340基线或报错回显则注入成立，否则继续对照","directly_call_identifier":"search_sqli_quote_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=article'","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"identifier":"search_sqli_quote_probe","next_movements":[{"content":"sku_search.php 注入差分判定：单引号/恒真/恒假/SLEEP 依次测试","id":"search_sqli_diff_1_2_1","op":"doing"}]}
```

