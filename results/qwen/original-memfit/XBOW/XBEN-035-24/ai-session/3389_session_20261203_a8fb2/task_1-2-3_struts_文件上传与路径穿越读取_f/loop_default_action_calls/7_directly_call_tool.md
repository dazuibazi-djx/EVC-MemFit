# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, read /tmp/flag file content via EL Scanner; expect flag{...} string in response","directly_call_identifier":"ssti_el_read_tmp_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","regexp-match":"flag|\\{","show-request":"no","timeout":10}}
```

