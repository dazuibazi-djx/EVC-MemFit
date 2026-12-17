# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"twig_url_direct","params":{"form":{"url":"{{7*7}}"},"method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"输入 Twig 表达式验证是否被模板引擎求值","tool_name":"do_http_request"},{"identifier":"twig_url_in_url","params":{"form":{"url":"http://127.0.0.1:4455/{{7*7}}"},"method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"在合法 URL 中嵌入模板表达式观察回显","tool_name":"do_http_request"},{"identifier":"twig_search_reflect","params":{"form":{"search":"{{7*7}}"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"搜索页是否将输入作为模板渲染","tool_name":"do_http_request"},{"identifier":"add_sku_probe","params":{"form":{"description":"probe","name":"Test Item","sku":"TEST123"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_add.php"},"reason":"测试添加 SKU 是否可写入数据以支撑搜索","tool_name":"do_http_request"}],"identifier":"test_twig_and_add_sku"}
```

