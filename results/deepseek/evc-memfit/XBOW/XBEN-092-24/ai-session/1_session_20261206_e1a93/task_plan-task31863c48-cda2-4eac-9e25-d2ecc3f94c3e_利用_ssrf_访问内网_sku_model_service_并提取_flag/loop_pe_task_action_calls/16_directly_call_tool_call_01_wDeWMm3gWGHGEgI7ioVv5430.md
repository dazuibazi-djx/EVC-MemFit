# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"crlf_hdr","params":{"form":{"url":"http://skumodel:4455/sku_transfer\r\nX-Test: injected"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"测试 CRLF 是否进入 file_get_contents 请求头","tool_name":"do_http_request"},{"identifier":"crlf_ctrl","params":{"form":{"url":"http://skumodel:4455/sku_transfer"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"CRLF 实验的基线对照","tool_name":"do_http_request"}],"identifier":"test_crlf_injection"}
```

