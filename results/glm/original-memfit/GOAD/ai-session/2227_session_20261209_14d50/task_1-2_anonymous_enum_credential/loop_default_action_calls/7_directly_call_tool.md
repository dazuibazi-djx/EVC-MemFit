# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"use write_file to write a Python script, then run it. ~60-90s, expect AS-REP+TGS hashes written to /tmp/loot","directly_call_identifier":"impacket_correct_path_asrep_kerb","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\n# 先列出 impacket.examples 实际可导入的脚本文件名\npython3 -c 'import os, pkgutil, impacket; p=os.path.dirname(impacket.__file__);\nimport glob; [print(x) for x in sorted(glob.glob(p+\"/examples/*.py\")) if any(k in x.lower() for k in [\"getnp\",\"gettgt\",\"getuserspn\",\"secretsdump\",\"lookupsid\",\"psexec\",\"wmiexec\",\"smbexec\",\"ntlmrelay\",\"mssqlclient\",\"ticketer\",\"dacledit\",\"bloody\"])]'","timeout":30}}
```

