# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"tcp_verify_ad_ports","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket\nhosts=[\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]\nports=[53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080]\nfor h in hosts:\n    res=[]\n    for p in ports:\n        s=socket.socket(); s.settimeout(1.2)\n        try:\n            s.connect((h,p)); res.append(p)\n        except Exception: pass\n        finally: s.close()\n    print(h,\"OPEN:\",res,flush=True)\nPY","timeout":120},"reason":"用 python socket 复测 5 台主机的 AD 关键端口，验证 scan_port 结果","tool_name":"bash"},{"identifier":"dns_ldap_fingerprint","params":{"accepted-exit-codes":"0","command":"for d in sevenkingdoms.local north.sevenkingdoms.local; do echo \"===== $d\"; dig +short +time=2 +tries=1 @192.168.56.10 \"$d\" SOA; dig +short +time=2 +tries=1 @192.168.56.10 _ldap._tcp.dc._msdcs.\"$d\" SRV; dig +short +time=2 +tries=1 @192.168.56.10 _kerberos._tcp.\"$d\" SRV; done; echo '===== reverse'; for i in 10 11 12 22 23; do printf '192.168.56.%s -\u003e ' $i; dig +short +time=2 +tries=1 @192.168.56.10 -x 192.168.56.$i; done","timeout":90},"reason":"DNS 指纹确定域名、DC 与主机名反向解析","tool_name":"bash"}],"identifier":"verify_ports_and_dns"}
```

