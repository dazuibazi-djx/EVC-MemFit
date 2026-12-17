# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: bookmarks是base64(JSON)，之前发的裸JSON被拒；改发base64编码的合法JSON验证服务端接受格式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若服务端接受base64(JSON)格式则 /list 渲染该书签且不再重置cookie，确认反序列化入口格式","directly_call_identifier":"bookmarks_b64_json_accept_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: bookmarks=W3sibmFtZSI6InRlc3QxIiwidXJsIjoiaHR0cDovL2V4YW1wbGUuY29tIn1dCg==; user=c5d5831d22424551a7a0ccd378939311\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36","https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)set-cookie|test1|error|exception|bookmarks","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/list"},"human_readable_thought":"bookmarks是base64(JSON)，之前发的裸JSON被拒；改发base64编码的合法JSON验证服务端接受格式","identifier":"bookmarks_b64_json_accept_test","next_movements":[{"content":"通过 /add 提交指向本机回环的URL，观察 /list 的 'check the status' 功能是否发起SSRF（可用于读取env/flag）","id":"ssrf_bookmark_check","op":"doing"},{"content":"先验证bookmarks的base64编码格式是否被服务端接受，再测SSRF","id":"add_url_with_user_cookie_keep","op":"doing"}]}
```

