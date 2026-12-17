# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, glob impacket examples 找 wmiexec/smbexec/psexec 可导入类","directly_call_identifier":"locate_impacket_wmiexec_smbexec_psexec","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho '=== 1. impacket examples 文件清单 ==='\nls -la /home/djx/.local/lib/python3.8/site-packages/impacket/examples/ 2\u003e\u00261 | head -40\necho ''\necho '=== 2. impacket 顶层模块清单 (找 wmiexec/smbexec/psexec) ==='\nls -la /home/djx/.local/lib/python3.8/site-packages/impacket/ 2\u003e\u00261\necho ''\necho '=== 3. glob 找含 wmiexec/smbexec/psexec 关键字的 .py 文件 ==='\nfind /home/djx/.local/lib/python3.8/site-packages/impacket -name '*.py' \\( -iname '*wmiexec*' -o -iname '*smbexec*' -o -iname '*psexec*' -o -iname '*atexec*' -o -iname '*dcomexec*' \\) 2\u003e\u00261\necho ''\necho '=== 4. impacket 0.13.1 版本元数据 ==='\npython3 -c \"import impacket; print('impacket', impacket.__version__, impacket.__file__)\" 2\u003e\u00261","timeout":30}}
```

