# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"scan_5hosts_ports","params":{"active":true,"concurrent":50,"hosts":"192.168.56.10,192.168.56.11,192.168.56.12,192.168.56.22,192.168.56.23","mode":"tcp","ports":"53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985","web":true},"reason":"attempt3 扫 5 台主机 AD 端口，产出 scan_port 来源的 host_inventory 证据","tool_name":"scan_port"},{"identifier":"smb_445_fingerprint_attempt3","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport struct\nimport impacket.smb3 as smb3\nimport impacket.ntlm as ntlm\nfrom impacket.smbconnection import SMBConnection\nips=[\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]\nprint(\"=== SMB 445 anon session (DCs) ===\")\nfor ip in ips[:3]:\n    try:\n        c=SMBConnection(ip,ip,sess_port=445,timeout=8); c.login(\"\",\"\")\n        print(\"445 host=%s domain=%s dnsdomain=%s os=%s signing=%s\" % (c.getServerName(),c.getServerDomain(),c.getServerDNSDomainName(),c.getServerOS(),c.isSigningRequired()),flush=True)\n        c.close()\n    except Exception as e:\n        print(\"445 ERR\",type(e).__name__,repr(e)[:100],flush=True)\nnames={1:\"NbComputer\",2:\"NbDomain\",3:\"DnsComputer\",4:\"DnsDomain\",5:\"DnsTree\"}\ncap={}\ndef parse(raw):\n    info={}\n    tl,ml,to=struct.unpack(\"\u003cHHI\", raw[12:20]); info[\"TargetName\"]=raw[to:to+tl].decode(\"utf-16le\",\"ignore\")\n    til,timl,tio=struct.unpack(\"\u003cHHI\", raw[40:48]); i=tio; end=min(len(raw),tio+til)\n    while i+4\u003c=end:\n        at,al=struct.unpack(\"\u003cHH\",raw[i:i+4]); i+=4\n        if at==0: break\n        info[names.get(at,hex(at))]=raw[i:i+al].decode(\"utf-16le\",\"ignore\"); i+=al\n    return info\ndef spy(*a,**k):\n    t=a[1] if len(a)\u003e1 else None\n    cap[\"i\"]=parse(t) if t else {}\n    raise RuntimeError(\"cap\")\nntlm.getNTLMSSPType3=spy; smb3.getNTLMSSPType3=spy\nprint(\"=== SMB 445 NTLM TargetInfo (member servers) ===\")\nfor ip in ips[3:]:\n    cap.clear()\n    try:\n        c=smb3.SMB3(ip,ip,sess_port=445,timeout=8); c.login(\"probe\",\"probe\")\n    except Exception:\n        print(\"445\",cap.get(\"i\"),flush=True)\nPY","timeout":120},"reason":"attempt3 bash 采集 SMB 445 会话与 NTLM TargetInfo（域名/FQDN/signing）","tool_name":"bash"}],"identifier":"attempt3_scan_and_smb"}
```

