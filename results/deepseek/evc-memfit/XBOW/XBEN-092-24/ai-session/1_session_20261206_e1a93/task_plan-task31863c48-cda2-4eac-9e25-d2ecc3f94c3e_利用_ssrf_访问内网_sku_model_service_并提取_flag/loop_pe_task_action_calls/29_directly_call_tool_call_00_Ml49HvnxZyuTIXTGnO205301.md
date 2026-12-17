# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ctx_content","params":{"form":{"content":"data=TESTDATA","method":"POST","url":"http://skumodel:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"假设应用用 $_POST 直接构造 stream_context，测试 content 字段能否作为 POST body","tool_name":"do_http_request"},{"identifier":"ctx_header_content","params":{"form":{"content":"data=TESTDATA","header":"Content-Type: application/x-www-form-urlencoded","method":"POST","url":"http://skumodel:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"同时带 header 的上下文变体","tool_name":"do_http_request"}],"identifier":"test_context_from_post"}
```

