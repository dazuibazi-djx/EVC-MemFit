# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp; for u in \"https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt\" \"https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt\"; do echo \"try $u\"; timeout 90 curl -sSL -o rk.tmp \"$u\"; ls -la rk.tmp; file rk.tmp | head -1; sz=$(stat -c%s rk.tmp); if [ \"$sz\" -gt 100000 ]; then echo GOT; break; fi; done; echo '--- head ---'; head -3 rk.tmp","timeout":150},"identifier":"download_rockyou_and_crack"}
```

