# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fwd_method_data","params":{"form":{"data":"TESTDATA","method":"POST","url":"http://skumodel:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"同时提交 method=POST 与 data，验证应用是否用参数构造 POST 上下文","tool_name":"do_http_request"},{"identifier":"fwd_httpmethod_data","params":{"form":{"data":"TESTDATA","http_method":"POST","url":"http://skumodel:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"参数名 http_method 变体对照","tool_name":"do_http_request"},{"identifier":"fwd_type_data","params":{"form":{"data":"TESTDATA","type":"POST","url":"http://skumodel:4455/sku_process"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"参数名 type 变体对照","tool_name":"do_http_request"}],"identifier":"test_method_param_forwarding"}
```

