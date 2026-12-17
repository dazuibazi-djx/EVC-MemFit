# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\n../travname\r\n--BOUND\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\nnotanemail\r\n--BOUND\r\nContent-Disposition: form-data; name=\"articleFile\"; filename=\"v.txt\"\r\nContent-Type: text/plain\r\n\r\nVAL\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","keyword":"error","method":"POST","regexp-match":"(error|Thank|Invalid|invalid|Warning|not)","url":"http://127.0.0.1:32826/posts/upload-article.php"},"identifier":"upload_validation_probe"}
```

