# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"下载 flask-unsign 官方 wordlist.txt 到本地，供 --wordlist 使用","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 120 curl -sL -o /tmp/wordlist.txt https://raw.githubusercontent.com/Paradoxis/Flask-Unsign-wordlists/master/wordlists/wordlist.txt; echo exit=$?; wc -l /tmp/wordlist.txt 2\u003e\u00261; head -5 /tmp/wordlist.txt 2\u003e\u00261","timeout":130},"identifier":"download_wordlist"}
```

