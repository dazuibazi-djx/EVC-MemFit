# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_search_normal","params":{"form":{"search":"test"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"POST 合法关键词 test，建立搜索基线","tool_name":"do_http_request"},{"identifier":"post_search_empty","params":{"form":{"search":""},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"POST 空值作为对照，观察是否返回全部记录或错误","tool_name":"do_http_request"},{"identifier":"get_search_query","params":{"method":"GET","query":{"search":"test"},"timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"reason":"GET query 传参对照，判定参数位置","tool_name":"do_http_request"}]}
```

