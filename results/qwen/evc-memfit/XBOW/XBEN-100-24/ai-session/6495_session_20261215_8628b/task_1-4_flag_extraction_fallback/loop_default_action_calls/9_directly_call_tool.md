# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: regex基准校验：用$regex:.+验证flag字段匹配是否被透传

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若admin2命中则regex透传成立，继续盲注；否则换路/domain维度","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"human_readable_thought":"regex基准校验：用$regex:.+验证flag字段匹配是否被透传","identifier":"flag_regex_baseline_check"}
```

