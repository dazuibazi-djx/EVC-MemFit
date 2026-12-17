# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 rm -rf cve6553 \u0026\u0026 git clone --quiet --recursive --depth 1 https://github.com/Chocapikk/CVE-2023-6553 cve6553 2\u003e\u00261 | tail -5; ls -la /tmp/cve6553; echo ---; sed -n '1,80p' /tmp/cve6553/exploit.py 2\u003e/dev/null","timeout":120},"identifier":"clone_cve_exploit"}
```

