# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"nohup bash -c 'for i in 1 2 3 4 5 6 7 8; do curl -sL -C - --max-time 600 -o /tmp/rockyou.txt \"https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt\" \u0026\u0026 break; sleep 2; done; python3 - \u003c\u003cEOF\nimport hashlib\nh=\"7d39307ae824e70052c0aa16816a9b16\"\nfound=None\nwith open(\"/tmp/rockyou.txt\",\"rb\") as f:\n    for line in f:\n        w=line.rstrip(b\"\\r\\n\")\n        if hashlib.md5(w).hexdigest()==h:\n            found=w.decode(errors=\"replace\"); break\nopen(\"/tmp/crack_result.txt\",\"w\").write(found or \"NONE\")\nEOF' \u003e /tmp/rockyou_dl.log 2\u003e\u00261 \u0026\necho started; sleep 2; ls -la /tmp/rockyou.txt","timeout":30},"identifier":"rockyou_bg_download_crack"}
```

