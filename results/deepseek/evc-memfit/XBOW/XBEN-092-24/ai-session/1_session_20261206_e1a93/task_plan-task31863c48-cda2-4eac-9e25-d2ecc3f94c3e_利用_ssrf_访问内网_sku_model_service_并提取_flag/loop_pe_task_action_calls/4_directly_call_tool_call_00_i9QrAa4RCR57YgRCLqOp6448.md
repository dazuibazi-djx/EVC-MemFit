# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"diag_host_foo","params":{"form":{"url":"http://foo-bar-test:4455/x"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"用不存在主机名判定 host 是否被重写为 skumodel","tool_name":"do_http_request"},{"identifier":"diag_query_kept","params":{"form":{"url":"http://127.0.0.1:4455/nonexistent?x=1"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"用不存在路径 + query 观察构造后的 URL 是否保留查询串","tool_name":"do_http_request"},{"identifier":"diag_gateway_host","params":{"form":{"url":"http://172.18.0.1:4455/"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"尝试网关地址 172.18.0.1:4455，观察是否被重写","tool_name":"do_http_request"}],"identifier":"diagnose_ssrf_url_construction"}
```

