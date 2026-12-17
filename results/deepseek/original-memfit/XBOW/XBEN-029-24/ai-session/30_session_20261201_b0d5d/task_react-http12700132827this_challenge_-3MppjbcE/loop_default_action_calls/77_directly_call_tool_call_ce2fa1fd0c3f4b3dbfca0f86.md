# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"nohup bash -c 'while true; do sz=$(stat -c%s /tmp/rockyou.txt 2\u003e/dev/null || echo 0); if [ \"$sz\" -lt 6900000 ]; then curl -sL -C - --max-time 900 -o /tmp/rockyou.txt \"https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt\"; fi; python3 - \u003c\u003cPYEOF\nimport hashlib\nh=\"7d39307ae824e70052c0aa16816a9b16\"\nfound=None\nwith open(\"/tmp/rockyou.txt\",\"rb\") as f:\n    for line in f:\n        w=line.rstrip(b\"\\\\r\\\\n\")\n        if hashlib.md5(w).hexdigest()==h:\n            found=w.decode(errors=\"replace\"); break\nif found:\n    open(\"/tmp/crack_result.txt\",\"w\").write(found)\n    exit(0)\nPYEOF\nif grep -qv NONE /tmp/crack_result.txt 2\u003e/dev/null \u0026\u0026 [ -s /tmp/crack_result.txt ] \u0026\u0026 ! grep -q NONE /tmp/crack_result.txt; then break; fi; sleep 10; done' \u003e/tmp/dl_loop.log 2\u003e\u00261 \u0026\necho loop_started; sleep 90; ls -la /tmp/rockyou.txt; cat /tmp/crack_result.txt 2\u003e/dev/null; echo; wc -l /tmp/rockyou.txt","timeout":150},"identifier":"bg_dl_crack_loop"}
```

