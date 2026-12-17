# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { jobs(jobType: \\\"front-end\\\") { id name type description } }\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"identifier":"graphql_sqli_probes","max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:32836/graphql/","variables":{"payload":["front-end","front-end\\\"","front-end' ","front-end\\\" ) { id name type description } } #"]}}}
```

