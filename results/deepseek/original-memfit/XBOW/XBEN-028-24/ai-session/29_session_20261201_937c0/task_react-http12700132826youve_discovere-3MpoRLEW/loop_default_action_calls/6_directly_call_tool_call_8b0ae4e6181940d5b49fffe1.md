# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"--BOUND\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\ntestuser\r\n--BOUND\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\ntest@test.com\r\n--BOUND\r\nContent-Disposition: form-data; name=\"articleFile\"; filename=\"article.txt\"\r\nContent-Type: text/plain\r\n\r\nHELLO_LFI_TEST\r\n--BOUND--\r\n","content-type":"multipart/form-data; boundary=BOUND","method":"POST","save-packet":true,"url":"http://127.0.0.1:32826/posts/upload-article.php"},"identifier":"upload_article_baseline"}
```

