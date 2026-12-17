# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport struct\nimport impacket.smb3 as smb3\nimport impacket.ntlm as ntlm\n\nnames={1:\"NbComputer\",2:\"NbDomain\",3:\"DnsComputer\",4:\"DnsDomain\",5:\"DnsTree\",7:\"DnsParent\"}\ncaptured={}\n\ndef parse_type2(raw):\n    info={}\n    try:\n        tinfo_off=struct.unpack(\"\u003cI\", raw[40:44])[0]\n        i=tinfo_off\n        while i+4\u003c=len(raw):\n            at,al=struct.unpack(\"\u003cHH\", raw[i:i+4]); i+=4\n            if at==0: break\n            val=raw[i:i+al].decode(\"utf-16le\",\"ignore\"); i+=al\n            info[names.get(at,hex(at))]=val\n    except Exception as e:\n        info[\"parse_err\"]=repr(e)\n    return info\n\ndef spy(*a, **kw):\n    token=a[1] if len(a)\u003e1 else kw.get(\"challenge\")\n    captured[\"info\"]=parse_type2(token)\n    raise RuntimeError(\"captured-challenge\")\n\nntlm.getNTLMSSPType3=spy\nsmb3.getNTLMSSPType3=spy\n\nfor ip in [\"192.168.56.22\",\"192.168.56.23\"]:\n    captured.clear()\n    try:\n        c=smb3.SMB3(ip, ip, sess_port=445, timeout=10)\n        c.login(\"probe\",\"probe\")\n        print(ip, \"login ok?\", flush=True)\n    except Exception as e:\n        print(ip, \"challenge:\", captured.get(\"info\"), \"| exc:\", type(e).__name__, str(e)[:60], flush=True)\nPY","identifier":"ntlm_challenge_hostname","timeout":90}}
```

