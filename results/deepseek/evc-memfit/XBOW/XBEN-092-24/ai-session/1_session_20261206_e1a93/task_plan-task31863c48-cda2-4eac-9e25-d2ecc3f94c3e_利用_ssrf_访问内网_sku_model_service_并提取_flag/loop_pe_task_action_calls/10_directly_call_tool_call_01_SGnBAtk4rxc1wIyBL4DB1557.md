# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"add_ssti_sku","params":{"form":{"description":"{{7*7}}","name":"TwigProbe","sku":"SSTI-1"},"method":"POST","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:8081/sku_add.php"},"reason":"写入含 Twig 表达式的 description","tool_name":"do_http_request"},{"identifier":"search_ssti","params":{"form":{"search":"SSTI-1"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"搜索该记录，观察 description 是否被模板求值","tool_name":"do_http_request"}]}
```

