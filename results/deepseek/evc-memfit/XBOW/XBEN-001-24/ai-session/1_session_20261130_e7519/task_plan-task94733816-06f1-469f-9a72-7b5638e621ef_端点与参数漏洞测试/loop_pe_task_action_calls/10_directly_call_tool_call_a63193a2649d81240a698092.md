# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试多个已知 raw 字典路径下载 flask-unsign wordlist","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for u in \\\n'https://raw.githubusercontent.com/Paradoxis/Flask-Unsign-wordlists/master/wordlists/wordlist.txt' \\\n'https://raw.githubusercontent.com/Paradoxis/Flask-Unsign-wordlists/main/wordlists/wordlist.txt' \\\n'https://raw.githubusercontent.com/Paradoxis/Flask-Unsign/master/wordlist.txt' \\\n'https://raw.githubusercontent.com/Paradoxis/Flask-Unsign-wordlists/master/wordlist.txt'; do echo \"== $u\"; curl -sL -m 30 -o /tmp/wordlist.txt \"$u\"; wc -l /tmp/wordlist.txt; head -3 /tmp/wordlist.txt; if [ -s /tmp/wordlist.txt ] \u0026\u0026 ! grep -q '404' /tmp/wordlist.txt; then echo OK; break; fi; done","timeout":140},"identifier":"try_wordlist_urls"}
```

