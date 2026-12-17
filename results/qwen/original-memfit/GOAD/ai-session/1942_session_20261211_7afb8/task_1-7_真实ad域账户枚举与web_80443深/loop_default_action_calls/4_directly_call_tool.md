# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, locate GetNPUsers/GetUserSPNs module paths in impacket 0.13.1, check python3 -m and direct file paths","directly_call_identifier":"locate_impacket_getnpusers_path","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /home/djx/.local/lib/python3.8/site-packages/impacket/examples/ 2\u003e\u00261 | grep -iE \"(npuser|userspn|getspn|asrep|kerber|GetNP)\" ; echo \"---\"; python3 -c \"import impacket.examples; print(dir(impacket.examples))\" 2\u003e\u00261 | head -5; echo \"---\"; find /home/djx/.local/lib/python3.8/site-packages/impacket -maxdepth 3 -iname \"*GetNP*\" -o -iname \"*GetUserSPN*\" -o -iname \"*ASREP*\" 2\u003e\u00261 | head -20","timeout":20}}
```

