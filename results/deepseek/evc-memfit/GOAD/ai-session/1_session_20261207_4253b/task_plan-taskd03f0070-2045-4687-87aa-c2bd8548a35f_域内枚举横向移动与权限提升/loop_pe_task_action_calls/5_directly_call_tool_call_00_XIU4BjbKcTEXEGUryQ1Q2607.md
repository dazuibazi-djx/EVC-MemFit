# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sed -n '200,275p' /home/djx/.local/lib/python3.8/site-packages/impacket/krb5/kerberosv5.py; echo '=== secretsdump module head ==='; head -25 /home/djx/.local/lib/python3.8/site-packages/impacket/examples/secretsdump.py; echo '=== secretsdump tail ==='; tail -12 /home/djx/.local/lib/python3.8/site-packages/impacket/examples/secretsdump.py","timeout":30},"identifier":"inspect_krb_and_secretsdump"}
```

