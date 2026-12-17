# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正转义：用 normal'' 产生正常' 闭合SQL字符串执行UNION提取description列

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect data.jobs with description values (likely flag) in type field; MUST use normal'' not normal''''","directly_call_identifier":"sqli_union_extract_description","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32809/graphql/"},"human_readable_thought":"修正转义：用 normal'' 产生正常' 闭合SQL字符串执行UNION提取description列","identifier":"sqli_union_extract_description"}
```

