# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用GraphQL variables传参避免引号转义混乱，提取description列

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect type field with flag from description column; using GraphQL variables to avoid nested quote escaping","directly_call_identifier":"sqli_variables_extract_description","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32809/graphql/"},"human_readable_thought":"改用GraphQL variables传参避免引号转义混乱，提取description列"}
```

