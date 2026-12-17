# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_url.php forwards JSON body to internal /sku_process when Content-Type is application/json","directly_call_identifier":"test_sku_url_ssrf_post_body_forward","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"url\":\"http://127.0.0.1:4455/sku_process\",\"sku\":\"test123\",\"name\":\"test\",\"description\":\"test\"}","content-type":"application/json","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"测试sku_url.php是否可以通过特定方式转发POST body到内部/sku_process端点，尝试使用multipart/form-data或JSON body格式","id":"test_sku_url_ssrf_post_body_forward","op":"doing"}]}
```

