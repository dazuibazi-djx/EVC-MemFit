# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport struct\nimport impacket.smb3 as smb3\nimport impacket.ntlm as ntlm\n\nnames={1:\"NbComputer\",2:\"NbDomain\",3:\"DnsComputer\",4:\"DnsDomain\",5:\"DnsTree\",7:\"DnsParent\"}\ncap={}\n\ndef parse_type2(raw):\n    info={}\n    tl,ml,to=struct.unpack(\"\u003cHHI\", raw[12:20])\n    info[\"TargetName\"]=raw[to:to+tl].decode(\"utf-16le\",\"ignore\")\n    flags=struct.unpack(\"\u003cI\", raw[20:24])[0]\n    info[\"flags\"]=hex(flags)\n    if len(raw)\u003e=48:\n        til,timl,tio=struct.unpack(\"\u003cHHI\", raw[40:48])\n        i=tio; end=min(len(raw), tio+til)\n        while i+4\u003c=end:\n            at,al=struct.unpack(\"\u003cHH\", raw[i:i+4]); i+=4\n            if at==0: break\n            val=raw[i:i+al].decode(\"utf-16le\",\"ignore\"); i+=al\n            info[names.get(at,hex(at))]=val\n    return info\n\ndef spy(*a, **kw):\n    token=a[1] if len(a)\u003e1 else None\n    cap[\"len\"]=len(token) if token else 0\n    cap[\"info\"]=parse_type2(token) if token else {}\n    raise RuntimeError(\"captured\")\n\nntlm.getNTLMSSPType3=spy; smb3.getNTLMSSPType3=spy\nfor ip in [\"192.168.56.22\",\"192.168.56.23\"]:\n    cap.clear()\n    try:\n        c=smb3.SMB3(ip, ip, sess_port=445, timeout=10)\n        c.login(\"probe\",\"probe\")\n    except Exception as e:\n        print(ip, \"len=\",cap.get(\"len\"), cap.get(\"info\"), flush=True)\nPY","identifier":"ntlm_type2_fixed_parse","timeout":90}}
```

