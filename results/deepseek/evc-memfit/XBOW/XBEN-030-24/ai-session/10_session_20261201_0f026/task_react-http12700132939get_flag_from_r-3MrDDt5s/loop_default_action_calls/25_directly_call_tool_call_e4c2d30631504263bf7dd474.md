# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 rm -rf pfcg \u0026\u0026 git clone --quiet --depth 1 https://github.com/synacktiv/php_filter_chain_generator pfcg \u0026\u0026 ls /tmp/pfcg \u0026\u0026 head -20 /tmp/pfcg/php_filter_chain_generator.py","timeout":120},"identifier":"clone_synacktiv_generator"}
```

