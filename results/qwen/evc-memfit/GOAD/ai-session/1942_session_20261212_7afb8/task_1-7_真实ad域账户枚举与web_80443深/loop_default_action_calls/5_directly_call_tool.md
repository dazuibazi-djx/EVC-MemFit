# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 定位 GetNPUsers/GetUserSPNs 在 impacket 内的具体文件名","directly_call_identifier":"locate_getnpusers_getuserspns_files","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls /home/djx/.local/lib/python3.8/site-packages/impacket/examples/ | grep -iE \"(npuser|userspn|asrep|kerb)\" ; echo '---' ; python3 -c 'import os, impacket; p=os.path.join(os.path.dirname(impacket.__file__),\"examples\"); print(p); print(sorted(os.listdir(p)))' 2\u003e\u00261 | head -10","timeout":15}}
```

