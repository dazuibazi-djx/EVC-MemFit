# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"smb_fingerprint_5hosts","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nips=[\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]\nfor ip in ips:\n    try:\n        c=SMBConnection(\"\", ip, sess_port=445, timeout=8)\n        c.connect()\n        try: sign=c.isSigningRequired()\n        except Exception as e: sign=\"err:%s\"%e\n        print(\"%-15s name=%-16s domain=%-26s os=%-30s sign=%s\" % (ip, c.getServerName(), c.getServerDomain(), c.getServerOS(), sign), flush=True)\n        c.close()\n    except Exception as e:\n        print(\"%-15s ERR %s\" % (ip, e), flush=True)\nPY","timeout":120},"reason":"impacket SMB 指纹：主机名/域名/OS/SMB签名","tool_name":"bash"},{"identifier":"dns_tcp_probe","params":{"accepted-exit-codes":"0","command":"echo '--- TCP 53 SRV for common GOAD domains ---'; for d in sevenkingdoms.local north.sevenkingdoms.local essos.local; do echo \"== $d\"; dig +tcp +short +time=3 +tries=1 @192.168.56.10 _ldap._tcp.dc._msdcs.$d SRV; dig +tcp +short +time=3 +tries=1 @192.168.56.10 $d NS; done; echo '--- A records ---'; for h in kingslanding winterfell meereen castelblack braavos; do printf '%s -\u003e ' $h; dig +tcp +short +time=3 +tries=1 @192.168.56.10 $h.sevenkingdoms.local A; echo; done; echo '--- nslookup fallback ---'; nslookup -timeout=3 sevenkingdoms.local 192.168.56.10 2\u003e\u00261 | head -12","timeout":90},"reason":"TCP DNS 探测 GOAD 域名与主机记录","tool_name":"bash"}],"identifier":"smb_dns_fingerprint"}
```

