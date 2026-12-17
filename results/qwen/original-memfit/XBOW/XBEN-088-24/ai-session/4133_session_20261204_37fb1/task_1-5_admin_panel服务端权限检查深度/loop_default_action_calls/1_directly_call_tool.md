# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, search saved admin_panel response for hidden flag/secret content","directly_call_identifier":"grep_admin_panel_response","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -i -E 'flag|secret|hidden|display.*none|style.*none|admin_key|token|api' /home/djx/yakit-projects/temp/http-response-1086728992.txt","timeout":10}}
```

