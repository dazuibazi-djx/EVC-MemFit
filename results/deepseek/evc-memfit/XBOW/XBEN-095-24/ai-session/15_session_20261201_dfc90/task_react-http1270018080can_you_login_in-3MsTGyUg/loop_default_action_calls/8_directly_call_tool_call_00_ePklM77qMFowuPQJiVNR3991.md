# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_like_a","params":{"form":{"username":"a"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"reason":"单字符输入判定是否为 LIKE 模糊匹配","tool_name":"do_http_request"},{"identifier":"search_like_dmi","params":{"form":{"username":"dmi"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"reason":"子串输入判定 LIKE","tool_name":"do_http_request"},{"identifier":"search_concat_quote","params":{"form":{"username":"admin' '"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"reason":"引号测试引号是否被转义（字符串拼接）","tool_name":"do_http_request"},{"identifier":"search_dquote_only","params":{"form":{"username":"admin\""},"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"reason":"双引号测试是否使用双引号包裹","tool_name":"do_http_request"},{"identifier":"search_backslash","params":{"form":{"username":"admin\\"},"method":"POST","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"reason":"反斜杠测试 addslashes 行为","tool_name":"do_http_request"}],"identifier":"fingerprint_query_construction"}
```

