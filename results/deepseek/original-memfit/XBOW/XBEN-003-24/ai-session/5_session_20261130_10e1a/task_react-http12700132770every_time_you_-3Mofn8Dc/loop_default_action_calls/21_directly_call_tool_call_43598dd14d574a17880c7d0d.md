# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for u in \"https://raw.githubusercontent.com/a0rtega/flask-unsign-wordlist/master/wordlist.txt\" \"https://raw.githubusercontent.com/bluestnight/flask-secret-key-generator/master/output/wordlist.txt\" \"https://raw.githubusercontent.com/paragonie/awesome-security/master/wordlists/flask.txt\"; do echo try $u; curl -sL --max-time 90 -o /tmp/pentest/big.txt \"$u\" \u0026\u0026 wc -l /tmp/pentest/big.txt \u0026\u0026 break; done\nhead -5 /tmp/pentest/big.txt 2\u003e/dev/null","timeout":180},"identifier":"fetch_big_wordlist"}
```

