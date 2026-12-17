# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~50s, 用write_file写Python脚本再执行,抓5主机SMB Negotiate+LDAP rootDSE+Kerberos AS-REQ+HTTP banner,落地evidence_svc_fingerprint.txt","directly_call_identifier":"smb_ldap_krb_protocol_probe_5hosts","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nls /home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-2_service_fingerprinting/ 2\u003e\u00261\ncat /home/djx/yakit-projects/aispace/1942_session_20261211_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt 2\u003e\u00261 | head -20","timeout":15}}
```

