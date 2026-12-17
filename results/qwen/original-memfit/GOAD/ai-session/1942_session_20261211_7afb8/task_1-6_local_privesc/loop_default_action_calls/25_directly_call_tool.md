# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, locate impacket-secretsdump binary and run on .22/.23 with admin:Password123","directly_call_identifier":"find_impacket_secretsdump_path","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which impacket-secretsdump 2\u003e\u00261; ls /usr/local/bin/impacket* 2\u003e\u00261; ls ~/.local/bin/impacket* 2\u003e\u00261; python3 -c 'from impacket.examples import secretsdump; print(\"ok\")' 2\u003e\u00261; pip show impacket 2\u003e\u00261 | head -5","timeout":15}}
```

