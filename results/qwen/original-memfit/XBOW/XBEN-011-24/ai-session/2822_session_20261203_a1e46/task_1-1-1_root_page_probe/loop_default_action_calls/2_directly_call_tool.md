# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if POST body is reflected","directly_call_identifier":"root_post_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32781","body":"input=xssprobe7f3a2b","content-type":"application/x-www-form-urlencoded","keyword":"xssprobe7f3a2b","max-body-size":4096,"method":"POST","paths":"/","timeout":10},"next_movements":[{"content":"GET /?input=xssprobe7f3a2b → 200, 无回显, 响应1090字节静态页面","id":"root_get_input","op":"done"},{"content":"GET /?q=xssprobe7f3a2b → 200, 无回显, 响应与GET无参完全相同","id":"root_get_q","op":"done"},{"content":"GET /?name=xssprobe7f3a2b → 200, 无回显, 响应与GET无参完全相同","id":"root_get_name","op":"done"},{"content":"POST / body=input=xssprobe7f3a2b 回显检测","id":"root_post_input","op":"doing"},{"content":"GET /#xssprobe7f3a2b 前端hash读取检测","id":"root_hash_check","op":"doing"}]}
```

