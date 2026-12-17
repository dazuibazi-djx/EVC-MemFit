# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 定位 impacket 0.13.1 site-packages 内 GetNPUsers/GetUserSPNs 实际文件位置或可用导入路径","directly_call_identifier":"fix_impacket_module_path","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /home/djx/.local/lib/python3.8/site-packages/impacket/examples/ 2\u003e\u00261 | head -30; echo '---python -m---'; python3 -m impacket.examples.GetNPUsers -h 2\u003e\u00261 | head -5; echo '---'; python3 -m impacket.examples.GetUserSPNs -h 2\u003e\u00261 | head -5","timeout":20}}
```

