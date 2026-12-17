# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for u in 'https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt' 'https://gitlab.com/kalilinux/packages/wordlists/-/raw/kali/master/rockyou.txt.gz' 'https://raw.githubusercontent.com/zacheller/rockyou/master/rockyou.txt'; do echo \"== $u\"; curl -sL --max-time 90 -o /tmp/rockyou_try \"--range 0-100\" \"$u\" \u0026\u0026 head -c 60 /tmp/rockyou_try | xxd | head -3; done","timeout":300},"identifier":"probe_rockyou_mirrors"}
```

