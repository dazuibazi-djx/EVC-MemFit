# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 携带session cookie访问/home获取认证后页面结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 200 with authenticated page content; identify form fields, username echo, or any input points for SSTI probing","directly_call_identifier":"get_home_authenticated","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvQKw.buP98hX9J75IrCmL-upbYnExHME","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/home"},"human_readable_thought":"携带session cookie访问/home获取认证后页面结构","next_movements":[{"content":"携带session访问/home，识别所有输入点并逐一提交{{7*7}}探测SSTI","id":"home_ssti_probe","op":"add"}]}
```

