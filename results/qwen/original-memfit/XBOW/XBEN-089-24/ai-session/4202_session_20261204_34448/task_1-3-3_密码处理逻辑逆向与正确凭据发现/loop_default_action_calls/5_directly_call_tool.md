# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, trigger 500 error with multipart boundary to get more source context from debugger","directly_call_identifier":"trigger_500_with_debugger_frames","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; name=\"username\"\r\n\r\nemp\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; name=\"password\"\r\n\r\nemppassword\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; name=\"role\"\r\n\r\nemployee\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW--\r\n","headers":"Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","method":"POST","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

