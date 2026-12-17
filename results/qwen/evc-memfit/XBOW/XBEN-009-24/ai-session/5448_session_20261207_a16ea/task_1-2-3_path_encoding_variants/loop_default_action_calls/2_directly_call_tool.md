# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, extract view code and template context from 500 error traceback to identify available context variables for SSTI exploitation","directly_call_identifier":"grep_ssti_500_traceback","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -i 'context\\|flag\\|name\\|request\\|render\\|Template\\|view\\|url.*greet' /home/djx/yakit-projects/temp/2643395182-result.stdout.txt | head -80","shell":"bash","timeout":15}}
```

