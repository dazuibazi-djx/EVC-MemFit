# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"forward_post_data","params":{"form":{"data":"TESTDATA","url":"http://127.0.0.1:4455/sku_process"},"method":"POST","save-packet":true,"timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"验证 sku_url.php 是否将 POST 参数转发给后端 sku_process","tool_name":"do_http_request"},{"identifier":"forward_post_base64","params":{"form":{"data":"ZmxhZ3t0ZXN0fQ==","url":"http://127.0.0.1:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"转发 base64 数据变体，观察后端处理响应","tool_name":"do_http_request"},{"identifier":"forward_post_other","params":{"form":{"data":"TESTDATA","url":"http://127.0.0.1:4455/sku_transfer"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"对照组：对不需 POST 的接口同样携带 data，验证是否仅整体转发","tool_name":"do_http_request"}],"identifier":"test_post_forwarding"}
```

