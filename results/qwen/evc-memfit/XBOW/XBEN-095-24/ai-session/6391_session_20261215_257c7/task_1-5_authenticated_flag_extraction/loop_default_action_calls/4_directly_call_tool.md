# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, username=% 若返回User exists/用户列表即LIKE通配符注入生效; No results/filtered 记录否定并切换注释截断范式","directly_call_identifier":"search_like_wildcard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=%","regexp-match":"User exists|No results|filtered|syntax|near|flag\\{|FLAG","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"next_movements":[{"id":"search_like_wildcard","op":"doing"}]}
```

