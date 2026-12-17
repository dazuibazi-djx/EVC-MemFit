# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 for u in \"https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-100000.txt\" \"https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/500-worst-passwords.txt\"; do echo \"try $u\"; timeout 40 curl -sSL -o wl_$(basename $u) \"$u\" \u0026\u0026 wc -l wl_$(basename $u); done; ls -la /tmp/wl_* 2\u003e/dev/null","timeout":120},"identifier":"download_wordlists"}
```

