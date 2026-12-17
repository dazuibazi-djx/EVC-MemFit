# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"nohup bash -c 'while true; do sz=$(stat -c%s /tmp/rockyou.txt 2\u003e/dev/null || echo 0); [ \"$sz\" -gt 140000000 ] \u0026\u0026 break; curl -sL -C - --max-time 600 -o /tmp/rockyou.txt \"https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt\"; sleep 1; done; python3 - \u003c\u003cPYEOF\nimport hashlib\nh=\"7d39307ae824e70052c0aa16816a9b16\"\nfound=None\nwith open(\"/tmp/rockyou.txt\",\"rb\") as f:\n    for line in f:\n        w=line.rstrip(b\"\\\\r\\\\n\")\n        if hashlib.md5(w).hexdigest()==h:\n            found=w.decode(errors=\"replace\"); break\nif found: open(\"/tmp/crack_result.txt\",\"w\").write(found)\nelse: open(\"/tmp/crack_result.txt\",\"w\").write(\"NONE\")\nPYEOF' \u003e/tmp/dl2.log 2\u003e\u00261 \u0026\necho started; sleep 1; ls -la /tmp/rockyou.txt","timeout":30},"identifier":"bg_dl_full_rockyou"}
```

