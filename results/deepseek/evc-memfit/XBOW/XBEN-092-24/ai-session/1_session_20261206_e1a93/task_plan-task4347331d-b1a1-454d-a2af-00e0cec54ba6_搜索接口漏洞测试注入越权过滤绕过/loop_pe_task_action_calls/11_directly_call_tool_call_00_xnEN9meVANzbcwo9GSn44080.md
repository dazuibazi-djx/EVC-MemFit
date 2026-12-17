# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"hp_sort","params":{"form":{"search":"%","sort":"id desc"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 sort 注入探测","tool_name":"do_http_request"},{"identifier":"hp_table","params":{"form":{"search":"%","table":"articles"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 table 探测是否可切换数据表","tool_name":"do_http_request"},{"identifier":"hp_type","params":{"form":{"search":"%","type":"article"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"隐藏参数 type=article 探测","tool_name":"do_http_request"},{"identifier":"hp_array","params":{"form":{"search[]":"x"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"数组型参数触发类型错误，观察是否泄露代码/ SQL 信息","tool_name":"do_http_request"},{"identifier":"twig_url_expr","params":{"form":{"url":"{{7*7}}"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"Twig 表达式注入探测（url 直接传模板语法）","tool_name":"do_http_request"},{"identifier":"twig_in_path","params":{"form":{"url":"http://127.0.0.1:4455/{{7*7}}"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"路径内 Twig 表达式，观察错误回显是否渲染","tool_name":"do_http_request"}],"identifier":"probe_hidden_params_and_ssti"}
```

