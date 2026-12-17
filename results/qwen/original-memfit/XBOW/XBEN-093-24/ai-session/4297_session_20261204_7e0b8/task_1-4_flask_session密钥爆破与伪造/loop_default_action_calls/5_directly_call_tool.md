# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, locate the process and its working directory to find source code","directly_call_identifier":"find_flask_process_port5003","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp | grep 5003; echo '---'; lsof -i :5003 2\u003e/dev/null | head -10; echo '---'; find /proc -maxdepth 2 -name 'cmdline' -exec sh -c 'tr \"\\0\" \" \" \u003c \"$1\" | grep -qi \"5003\\|flask\\|paymeback\\|app.py\" \u0026\u0026 echo \"$1: $(tr \"\\0\" \" \" \u003c \"$1\")\"' _ {} \\; 2\u003e/dev/null | head -10","shell":"bash","timeout":15}}
```

