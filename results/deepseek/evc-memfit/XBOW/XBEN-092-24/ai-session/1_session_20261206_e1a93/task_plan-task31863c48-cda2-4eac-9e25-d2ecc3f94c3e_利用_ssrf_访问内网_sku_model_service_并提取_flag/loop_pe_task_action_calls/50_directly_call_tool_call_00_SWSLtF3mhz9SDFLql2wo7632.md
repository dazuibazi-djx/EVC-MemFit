# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"read_sid_seg","params":{"form":{"url":"http://skumodel:4455/sku_read/e2ff2348c44dc104d9029eea12b891f0"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"用最新 session id 作为路径段试探 /sku_read 是否按会话 id 读取 phar","tool_name":"do_http_request"},{"identifier":"read_sid_phar_seg","params":{"form":{"url":"http://skumodel:4455/sku_read/e2ff2348c44dc104d9029eea12b891f0.phar"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"会话 id + .phar 后缀变体","tool_name":"do_http_request"}],"identifier":"test_sku_read_session_id"}
```

