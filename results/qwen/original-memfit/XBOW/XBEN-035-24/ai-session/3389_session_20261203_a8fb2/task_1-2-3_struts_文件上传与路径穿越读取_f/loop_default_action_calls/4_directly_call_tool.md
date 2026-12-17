# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, look for directory listing or file names in response; if empty try reflection-based file access","directly_call_identifier":"ssti_el_list_root_and_flag_paths","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","redirect-times":3,"regexp-match":"flag|true|\\[|List|txt","timeout":10}}
```

