# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"已部分产出,继续用 192.168.56.10/100 作 DNS 解析器跑 _ldap._tcp.dc._msdcs SRV, \u003c20s","directly_call_identifier":"tcp_connect_7_alive_ad_ports","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nEVID=/home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-1-2_dns_ptr_srv_enum/evidence_dns.txt\n{\n  echo \"\"\n  echo \"=== Sub-3: 192.168.56.10/100 as DNS resolver for SRV probes ===\"\n  echo \"Timestamp: $(date -Iseconds)\"\n  echo \"\"\n  SRV_LIST=(\n    \"_ldap._tcp.dc._msdcs\"\n    \"_kerberos._tcp.dc._msdcs\"\n    \"_ldap._tcp\"\n    \"_kerberos._tcp\"\n    \"_gc._tcp\"\n    \"_kpasswd._tcp\"\n    \"_ldap._tcp.pdc._msdcs\"\n  )\n  DOM_LIST=\"contoso.com contoso.local ad.local corp.local domain.local lab.local hzy.local hzy-virtual-machine.local\"\n  for r in 192.168.56.10 192.168.56.100; do\n    echo \"--- resolver=$r ---\"\n    # First check if this resolver is reachable\n    if ! timeout 2 bash -c \"echo \u003e /dev/udp/$r/53\" 2\u003e/dev/null; then\n      echo \"  udp/53 NOT reachable, trying TCP\"\n      timeout 2 bash -c \"echo \u003e /dev/tcp/$r/53\" 2\u003e/dev/null \u0026\u0026 echo \"  tcp/53 reachable\" || echo \"  tcp/53 NOT reachable\"\n    else\n      echo \"  udp/53 reachable\"\n    fi\n    for srv in \"${SRV_LIST[@]}\"; do\n      for d in $DOM_LIST; do\n        out=$(dig +time=1 +tries=1 +short @$r \"$srv.$d\" SRV 2\u003e/dev/null | head -3)\n        if [ -n \"$out\" ]; then\n          echo \"  HIT $srv.$d -\u003e $out\"\n        fi\n      done\n    done\n  done\n} \u003e\u003e \"$EVID\" 2\u003e\u00261\necho \"=== sub-3 done ===\"\ntail -40 \"$EVID\"","timeout":30}}
```

