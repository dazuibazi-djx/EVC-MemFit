# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '--- tools ---'; for t in ffuf gobuster dirb dirsearch feroxbuster nikto nmap curl nc; do command -v $t \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo \"HAVE $t: $(command -v $t)\" || echo \"NO $t\"; done\necho '--- wordlists ---'\nls -la /usr/share/wordlists 2\u003e/dev/null | head -20\nls /usr/share/seclists 2\u003e/dev/null | head -5\nfind /usr/share -maxdepth 4 -type f \\( -name 'common.txt' -o -name 'directory-list-2.3-small.txt' -o -name 'raft-small-words.txt' \\) 2\u003e/dev/null | head -10\necho '--- Dockerfile full ---'\ncurl -sS --max-time 5 http://127.0.0.1:32979/Dockerfile | od -c | head -30","timeout":60},"identifier":"check_brute_tools_and_dockerfile"}
```

