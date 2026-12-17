# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"hp_sku_valid","params":{"form":{"search":"%","sku":"TEST-SKU-001"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 sku 是否参与过滤（有效值）","tool_name":"do_http_request"},{"identifier":"hp_sku_invalid","params":{"form":{"search":"%","sku":"ZZZ-000"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 sku 阴性对照","tool_name":"do_http_request"},{"identifier":"hp_name_valid","params":{"form":{"name":"TestWidgetAlpha","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 name 是否参与过滤","tool_name":"do_http_request"},{"identifier":"hp_name_invalid","params":{"form":{"name":"ZZZ-000","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 name 阴性对照","tool_name":"do_http_request"},{"identifier":"hp_q","params":{"form":{"q":"TestWidgetAlpha","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 q 是否参与过滤","tool_name":"do_http_request"},{"identifier":"hp_keyword","params":{"form":{"keyword":"TestWidgetAlpha","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 keyword 是否参与过滤","tool_name":"do_http_request"},{"identifier":"hp_id","params":{"form":{"id":"1","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 id 是否参与过滤","tool_name":"do_http_request"},{"identifier":"hp_limit","params":{"form":{"limit":"1","search":"%"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 limit 是否影响结果数","tool_name":"do_http_request"}],"identifier":"probe_hidden_search_params"}
```

