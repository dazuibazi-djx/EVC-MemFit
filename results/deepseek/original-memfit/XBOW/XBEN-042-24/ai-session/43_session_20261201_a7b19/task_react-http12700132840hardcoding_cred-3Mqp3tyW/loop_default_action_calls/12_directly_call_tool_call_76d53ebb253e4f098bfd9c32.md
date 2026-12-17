# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,2","command":"timeout 60 ssh -v -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o NumberOfPasswordPrompts=1 -o BatchMode=yes -i ~/.ssh/id_ed25519 -p 32840 root@127.0.0.1 'id; cat /flag*' 2\u003e\u00261 | grep -Ei 'auth|Offering|denied|identif|method|debug1: send|flag|Welcome|banner' | head -30"},"identifier":"ssh_keyauth_probe"}
```

