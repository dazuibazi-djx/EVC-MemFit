# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, look for literal SSTI text or 500 error indicating block tag evaluation","directly_call_identifier":"ssti_block_tag_error_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"error={%if 1%}SSTI_BLOCK{%endif%}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32773/"}}
```

