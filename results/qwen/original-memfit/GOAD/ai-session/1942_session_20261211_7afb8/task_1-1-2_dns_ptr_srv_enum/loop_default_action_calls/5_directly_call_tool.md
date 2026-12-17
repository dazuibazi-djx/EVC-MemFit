# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 对7主机做 TCP connect 关键端口探活,识别 Windows 主机与 AD 服务","directly_call_identifier":"tcp_connect_7_alive_ad_ports","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nEVID=/home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-1-2_dns_ptr_srv_enum/evidence_dns.txt\n{\n  echo \"\"\n  echo \"=== Sub-2: TCP connect port probe for 7 alive hosts ===\"\n  echo \"Timestamp: $(date -Iseconds)\"\n  echo \"\"\n  echo \"ip            21 22 53 80 88 135 139 389 443 445 464 636 3268 3269 3389 5985 5986 9389\"\n  PORTS=\"21 22 53 80 88 135 139 389 443 445 464 636 3268 3269 3389 5985 5986 9389\"\n  for ip in 192.168.56.1 192.168.56.10 192.168.56.11 192.168.56.12 192.168.56.22 192.168.56.23 192.168.56.100; do\n    LINE=\"$ip          \"\n    for p in $PORTS; do\n      if timeout 1 bash -c \"echo \u003e /dev/tcp/$ip/$p\" 2\u003e/dev/null; then\n        LINE=\"$LINE Y  \"\n      else\n        LINE=\"$LINE -  \"\n      fi\n    done\n    echo \"$LINE\"\n  done\n  echo \"\"\n  echo \"Legend: Y=open  -=closed/filtered (1s connect timeout)\"\n} \u003e\u003e \"$EVID\" 2\u003e\u00261\necho \"=== sub-2 done ===\"\ntail -30 \"$EVID\"","timeout":45}}
```

